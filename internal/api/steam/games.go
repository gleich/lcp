package steam

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"image/jpeg"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.mattglei.ch/lcp/internal/api"
	"go.mattglei.ch/lcp/internal/cache"
	"go.mattglei.ch/lcp/internal/secrets"
	"go.mattglei.ch/lcp/internal/storage/images"
	"go.mattglei.ch/lcp/pkg/lcp"
)

const (
	storeItemAssetsBaseURL = "https://shared.akamai.steamstatic.com/store_item_assets/"
	recentGamesCount       = 10
)

type lastPlayedTimesResponse struct {
	Response struct {
		Games []struct {
			AppID        int   `json:"appid"`
			LastPlaytime int64 `json:"last_playtime"`
		} `json:"games"`
	} `json:"response"`
}

type storeItem struct {
	AppID  int             `json:"appid"`
	Name   string          `json:"name"`
	Assets storeItemAssets `json:"assets"`
}

type storeItemsResponse struct {
	Response struct {
		StoreItems []storeItem `json:"store_items"`
	} `json:"response"`
}

// storeItemAssets holds the versioned asset paths Steam returns for a store item. Newer apps
// have a content hash in the filename (e.g. "803663.../header.jpg") while older apps return a
// bare filename, so the unhashed convenience path can 404. AssetURLFormat is a template like
// "steam/apps/4121170/${FILENAME}?t=1781141362" that we fill in per asset.
type storeItemAssets struct {
	AssetURLFormat string `json:"asset_url_format"`
	Header         string `json:"header"`
	LibraryHero    string `json:"library_hero"`
	CommunityIcon  string `json:"community_icon"`
}

func (a storeItemAssets) assetURL(appID int, filename string) string {
	format := cmp.Or(a.AssetURLFormat, fmt.Sprintf("steam/apps/%d/${FILENAME}", appID))
	return storeItemAssetsBaseURL + strings.Replace(format, "${FILENAME}", filename, 1)
}

func fetchStoreItems(appIDs []int) (map[int]storeItem, error) {
	ids := make([]map[string]int, len(appIDs))
	for i, id := range appIDs {
		ids[i] = map[string]int{"appid": id}
	}
	inputJSON, err := json.Marshal(map[string]any{
		"ids": ids,
		"context": map[string]string{
			"language":     "english",
			"country_code": "US",
		},
		"data_request": map[string]bool{
			"include_assets": true,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("encoding store items input json: %w", err)
	}

	params := url.Values{"input_json": {string(inputJSON)}}
	req, err := http.NewRequest(
		http.MethodGet,
		"https://api.steampowered.com/IStoreBrowseService/GetItems/v1/?"+params.Encode(),
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("creating request for steam store items: %w", err)
	}
	storeItems, err := api.RequestJSON[storeItemsResponse](req, logger)
	if err != nil {
		return nil, fmt.Errorf("sending request for store items: %w", err)
	}

	items := make(map[int]storeItem, len(storeItems.Response.StoreItems))
	for _, item := range storeItems.Response.StoreItems {
		items[item.AppID] = item
	}
	return items, nil
}

// recentGames uses ClientGetLastPlayedTimes instead of GetOwnedGames because it
// also includes games borrowed through Steam Family Sharing. It has no steamid parameter and
// always returns the games for the owner of the API key.
func recentGames() ([]lcp.SteamGame, error) {
	params := url.Values{"key": {secrets.ENV.SteamKey}}
	req, err := http.NewRequest(
		http.MethodGet,
		"https://api.steampowered.com/IPlayerService/ClientGetLastPlayedTimes/v1/?"+params.Encode(),
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("creating request for steam API last played times: %w", err)
	}
	lastPlayedTimes, err := api.RequestJSON[lastPlayedTimesResponse](req, logger)
	if err != nil {
		return nil, fmt.Errorf("sending request for last played times: %w", err)
	}

	playedGames := lastPlayedTimes.Response.Games
	sort.Slice(playedGames, func(i, j int) bool {
		return playedGames[j].LastPlaytime < playedGames[i].LastPlaytime
	})

	if len(playedGames) < recentGamesCount {
		return nil, cache.ErrSteamOwnedGamesEmpty
	}

	topGames := playedGames[:recentGamesCount]
	appIDs := make([]int, len(topGames))
	for i, g := range topGames {
		appIDs[i] = g.AppID
	}
	storeItems, err := fetchStoreItems(appIDs)
	if err != nil {
		return nil, err
	}
	gameDevices, err := loadGameDevices(context.Background())
	if err != nil {
		return nil, err
	}

	var games []lcp.SteamGame
	for _, g := range topGames {
		item := storeItems[g.AppID]
		if item.Name == "" {
			logger.Warn().Int("app_id", g.AppID).Msg("no store item found for game")
			continue
		}

		game := lcp.SteamGame{
			Name:  item.Name,
			AppID: g.AppID,
			IconURL: fmt.Sprintf(
				"https://media.steampowered.com/steamcommunity/public/images/apps/%d/%s.jpg",
				g.AppID,
				item.Assets.CommunityIcon,
			),
			RTimeLastPlayed: time.Unix(g.LastPlaytime, 0),
			URL:             fmt.Sprintf("https://store.steampowered.com/app/%d/", g.AppID),
			HeaderURL: item.Assets.assetURL(
				g.AppID,
				cmp.Or(item.Assets.Header, "header.jpg"),
			),
			LibraryHeroURL: item.Assets.assetURL(
				g.AppID,
				cmp.Or(item.Assets.LibraryHero, "library_hero.jpg"),
			),
			LibraryHeroLogoURL: item.Assets.assetURL(g.AppID, "logo.png"),
			LastPlayedDeviceID: gameDevices[strconv.Itoa(g.AppID)],
		}

		headerBlurHash, err := images.BlurHash(game.HeaderURL, jpeg.Decode, logger)
		if err != nil {
			logger.Warn().
				Err(err).
				Int("app_id", g.AppID).
				Msg("failed to generate header blurhash")
		} else {
			game.HeaderBlurHash = headerBlurHash
		}

		games = append(games, game)
	}
	if len(games) == 0 {
		return nil, cache.ErrSteamOwnedGamesEmpty
	}

	return games, nil
}
