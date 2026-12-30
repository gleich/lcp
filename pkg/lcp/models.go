package lcp

import "time"

type CacheResponseData interface {
	AppleMusicCacheResponse | []GitHubRepository | SteamCacheResponse | []Workout
}

type CacheData interface {
	AppleMusicCache | []GitHubRepository | SteamCacheResponse | []Workout
}

type AppleMusicCache struct {
	RecentlyPlayed []AppleMusicSong     `json:"recently_played"`
	Playlists      []AppleMusicPlaylist `json:"playlists"`
}

type AppleMusicCacheResponse struct {
	RecentlyPlayed    []AppleMusicSong            `json:"recently_played"`
	PlaylistSummaries []AppleMusicPlaylistSummary `json:"playlist_summaries"`
}

type AppleMusicSong struct {
	Track            string  `json:"track"`
	Artist           string  `json:"artist"`
	DurationInMillis int     `json:"duration_in_millis"`
	AlbumArtURL      *string `json:"album_art_url,omitempty"`
	AlbumArtBlurhash *string `json:"album_art_blurhash,omitempty"`
	URL              string  `json:"url"`
	ID               string  `json:"id"`
	PreviewAudioURL  *string `json:"preview_audio_url,omitempty"`

	AlbumArtPermissionsExpiration *time.Time `json:"-"`
}

type AppleMusicPlaylist struct {
	Name             string           `json:"name"`
	TrackCount       int              `json:"track_count"`
	Tracks           []AppleMusicSong `json:"tracks"`
	LastModified     time.Time        `json:"last_modified"`
	DurationInMillis int              `json:"duration_in_millis"`
	URL              string           `json:"url"`
	SpotifyID        string           `json:"spotify_id"`
	ID               string           `json:"id"`
}

type AppleMusicPlaylistSummary struct {
	Name            string           `json:"name"`
	TrackCount      int              `json:"track_count"`
	FirstFourTracks []AppleMusicSong `json:"first_four_tracks"`
	ID              string           `json:"id"`
}

type AppleMusicPlaylistResponse struct {
	Playlist   AppleMusicPlaylist `json:"playlist"`
	Pagination Pagination         `json:"pagination"`
}

type GitHubRepository struct {
	Name          string    `json:"name"`
	Owner         string    `json:"owner"`
	Language      string    `json:"language"`
	LanguageColor string    `json:"language_color"`
	Description   string    `json:"description"`
	UpdatedAt     time.Time `json:"updated_at"`
	ID            string    `json:"id"`
	URL           string    `json:"url"`
}

type SteamCacheResponse struct {
	Devices     []SteamDevice `json:"devices"`
	RecentGames []SteamGame   `json:"recent_games"`
}

type SteamGame struct {
	Name               string    `json:"name"`
	AppID              int       `json:"app_id"`
	IconURL            string    `json:"icon_url"`
	RTimeLastPlayed    time.Time `json:"rtime_last_played"`
	URL                string    `json:"url"`
	HeaderURL          string    `json:"header_url"`
	HeaderBlurHash     string    `json:"header_blur_hash"`
	LibraryHeroURL     string    `json:"library_hero_url"`
	LibraryHeroLogoURL string    `json:"library_hero_logo_url"`
	LastPlayedDeviceID string    `json:"last_played_device_id"`
}

type SteamDevice struct {
	ID        string `json:"id"`
	CPU       string `json:"cpu"`
	OS        string `json:"os"`
	GPU       string `json:"gpu"`
	MemoryGB  int    `json:"memory_gb"`
	StorageGB int    `json:"storage_gb"`
}

type GarminAccount struct {
	Days GarminDay `json:"days"`
}

type GarminDay struct {
	Steps     int `json:"steps"`
	StepsGoal int `json:"steps_goal"`
}

type Workout struct {
	Platform           string         `json:"platform"`
	Name               string         `json:"name"`
	SportType          string         `json:"sport_type"`
	StartDate          time.Time      `json:"start_date"`
	DarkModeMap        *WorkoutMap    `json:"dark_mode_map,omitempty"`
	LightModeMap       *WorkoutMap    `json:"light_mode_map,omitempty"`
	HasMap             bool           `json:"has_map"`
	Location           *string        `json:"location"`
	TotalElevationGain float32        `json:"total_elevation_gain,omitempty"`
	MovingTime         uint32         `json:"moving_time"`
	Distance           float32        `json:"distance,omitempty"`
	ID                 string         `json:"id"`
	HasHeartrate       bool           `json:"has_heartrate"`
	AverageHeartrate   float32        `json:"average_heartrate,omitempty"`
	HeartrateData      []int          `json:"heartrate_data"`
	HevyExercises      []HevyExercise `json:"hevy_exercises,omitempty"`
	HevyVolumeKG       float64        `json:"hevy_volume_kg,omitempty"`
	HevySetCount       int            `json:"hevy_set_count,omitempty"`
	Calories           float32        `json:"calories,omitempty"`

	// these fields are simply used for processing other fields and should not be included in the
	// JSON response. that is why they have the tag "-", which makes them not a part of the
	// response.
	MapPolyline string  `json:"-"`
	Latitude    float32 `json:"-"`
	Longitude   float32 `json:"-"`
}

type WorkoutMap struct {
	URL      string `json:"url"`
	Blurhash string `json:"blurhash"`
}

type HevyExercise struct {
	Title      string    `json:"title"`
	Sets       []HevySet `json:"sets"`
	SupersetID *int      `json:"superset_id"`
	ID         string    `json:"exercise_template_id"`
}

type HevySet struct {
	WeightKg        float64 `json:"weight_kg"`
	Reps            int     `json:"reps"`
	Type            string  `json:"type"`
	DurationSeconds *int    `json:"duration_seconds"`
}

type Pagination struct {
	Current int  `json:"current"`
	Total   int  `json:"total"`
	Next    *int `json:"next"`
}
