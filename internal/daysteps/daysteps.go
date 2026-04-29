package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	dataSplit := strings.Split(datastring, ",")
	if len(dataSplit) != 2 {
		return fmt.Errorf("slice length is not equal to 2")
	}

	countSteps, err := strconv.Atoi(dataSplit[0])
	if err != nil {
		return fmt.Errorf("conversion error: %w", err)
	}
	ds.Steps = countSteps
	if ds.Steps <= 0 {
		return fmt.Errorf("the number of steps must be a positive number")
	}

	duration, err := time.ParseDuration(dataSplit[1])
	if err != nil {
		return fmt.Errorf("duration error: %w", err)
	}
	ds.Duration = duration
	if ds.Duration <= 0 {
		return fmt.Errorf("the number of duration must be a positive number")
	}
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {

	typeTraning, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("spentenergy error: %w", err)
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, spentenergy.Distance(ds.Steps, ds.Height), typeTraning), nil
}
