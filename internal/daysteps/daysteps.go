package daysteps

import (
	"time"
	"strings"
	"strconv"
	"fmt"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	splitStr := strings.Split(datastring, ",")

	if len(splitStr) != 2 {
		return fmt.Errorf("")
	}

	numStr := splitStr[0]
	durationStr := splitStr[1]

	countSteps, err := strconv.Atoi(numStr)
	if err != nil {
		return err
	}

	if countSteps <= 0 {
		return fmt.Errorf("")
	}

	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return err
	}

	if duration <= 0 {
		return fmt.Errorf("")
	}

	ds.Steps = countSteps
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)

	countCalories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, countCalories)
	return result, nil
}
