package workouts

import (
	"fmt"
	"sort"
	"time"

	"go.mattglei.ch/lcp/internal/api/workouts/hevy"
	"go.mattglei.ch/lcp/internal/api/workouts/strava"
	"go.mattglei.ch/lcp/pkg/lcp"
)

func fetch() ([]lcp.Workout, error) {
	stravaActivities, err := strava.FetchActivities()
	if err != nil {
		return []lcp.Workout{}, err
	}

	hevyWorkouts, err := hevy.FetchWorkouts()
	if err != nil {
		return []lcp.Workout{}, err
	}

	activities := []lcp.Workout{}
	activities = append(activities, hevyWorkouts...)

	for _, s := range stravaActivities {
		conflict := false
		for _, h := range hevyWorkouts {
			diff := s.StartDate.Sub(h.StartDate)
			if diff < 0 {
				diff = -diff
			}
			if diff < time.Minute {
				conflict = true
				break
			}
		}
		if !conflict {
			activities = append(activities, s)
		}
	}

	sort.Slice(activities, func(i, j int) bool {
		return activities[i].StartDate.After(activities[j].StartDate)
	})

	// only store the first 20 activities
	activities = activities[:20]

	// fill in data for collected strava activities. this is done to keep the number of API requests
	// to strava to a minimum. Rate limits were getting hit when making requests for all strava
	// activities, so this should help mitigate that (especially when having to restart the
	// application during updates).
	for i := range activities {
		activity := &activities[i]
		if activity.Platform != "strava" {
			continue
		}

		details, err := strava.FetchActivityDetails(activity.ID)
		if err != nil {
			return nil, fmt.Errorf(
				"fetching activity details (id: %s, name: %s): %w",
				activity.ID,
				activity.Name,
				err,
			)
		}
		activity.Calories = details.Calories

		if activity.HasHeartrate {
			heartrateStream, err := strava.FetchHeartrate(activity.ID)
			if err != nil {
				return nil, fmt.Errorf(
					"fetching HR data for activity (id: %s, name: %s): %w",
					activity.ID,
					activity.Name,
					err,
				)
			}
			activity.HeartrateData = heartrateStream
		}

		if activity.HasMap {
			lightMap, err := strava.Map(activity.ID, activity.MapPolyline, false)
			if err != nil {
				return nil, fmt.Errorf("creating light mode map: %w", err)
			}
			darkMap, err := strava.Map(activity.ID, activity.MapPolyline, true)
			if err != nil {
				return nil, fmt.Errorf("creating dark mode map: %w", err)
			}
			activity.LightModeMap = lightMap
			activity.DarkModeMap = darkMap

			location, err := strava.FetchLocation(*activity)
			if err != nil {
				return nil, fmt.Errorf(
					"fetching location data (id: %s, name: %s): %w",
					activity.ID,
					activity.Name,
					err,
				)
			}
			activity.Location = location
		}
	}

	err = strava.RemoveOldMaps(activities)
	if err != nil {
		return nil, fmt.Errorf("removing old map images: %w", err)
	}

	return activities, nil
}
