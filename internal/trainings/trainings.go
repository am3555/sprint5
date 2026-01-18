package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	splitStr := strings.Split(datastring, ",")

	if len(splitStr) != 3 {
		return fmt.Errorf("")
	}

	stepsStr := splitStr[0]
	activeType := splitStr[1]
	durationStr := splitStr[2]

	countSteps, err := strconv.Atoi(stepsStr)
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

	t.Steps = countSteps
	t.Duration = duration
	t.TrainingType = activeType

	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию

	switch t.TrainingType {
	case "Ходьба":
		distance := spentenergy.Distance(t.Steps, t.Personal.Height)
		avgSpeed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)

		countCaloriesWalk, err := spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}

		resultWalk := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, avgSpeed, countCaloriesWalk)
		return resultWalk, nil

	case "Бег":
		distance := spentenergy.Distance(t.Steps, t.Personal.Height)
		avgSpeed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)

		countCaloriesRun, err := spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}

		resultRun := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, avgSpeed, countCaloriesRun)
		return resultRun, nil

	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
}
