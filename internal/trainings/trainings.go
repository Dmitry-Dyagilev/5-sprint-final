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
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	dataSplit := strings.Split(datastring, ",")
	if len(dataSplit) != 3 {
		return fmt.Errorf("slice length is not equal to 3")
	}

	countSteps, err := strconv.Atoi(dataSplit[0])
	if err != nil {
		return fmt.Errorf("conversion error: %w", err)
	}

	t.Steps = countSteps
	if t.Steps <= 0 {
		return fmt.Errorf("the number of steps must be a positive number")
	}

	t.TrainingType = dataSplit[1]

	duration, err := time.ParseDuration(dataSplit[2])
	if err != nil {
		return fmt.Errorf("duration error: %w", err)
	}
	t.Duration = duration
	if t.Duration <= 0 {
		return fmt.Errorf("the number of duration must be a positive number")
	}
	return nil
}

func (t Training) ActionInfo() (string, error) {
	var typeTraning float64
	var err error
	switch t.TrainingType {
	case "Бег":
		typeTraning, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		typeTraning, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", t.TrainingType)
	}
	if err != nil {
		return "", fmt.Errorf("spentenergy error: %w", err)
	}
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), spentenergy.Distance(t.Steps, t.Height), spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration), typeTraning), nil
}
