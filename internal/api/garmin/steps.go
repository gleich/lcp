package garmin

import (
	"fmt"
	"time"
)

type garminStepDayResponse struct {
	TotalSteps int `json:"totalSteps"`
	StepGoal   int `json:"stepGoal"`
}

func fetchSteps() ([]garminStepDayResponse, error) {
	var (
		zero   []garminStepDayResponse
		now    = time.Now()
		format = "2006-01-02"
	)
	startDate := now.AddDate(0, 0, -27).Format(format)
	endDate := now.Format(format)

	resp, err := sendGarminRequest[[]garminStepDayResponse](
		fmt.Sprintf("usersummary-service/stats/steps/daily/%s/%s", startDate, endDate),
	)
	if err != nil {
		return zero, fmt.Errorf("requesting step data from %s to %s: %w", startDate, endDate, err)
	}

	return resp, nil
}
