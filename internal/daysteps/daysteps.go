package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

var (
	errData         = errors.New("dataset error")
	errDataDuration = errors.New("dataset error - incorrect duration")
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	params := strings.Split(datastring, ",")
	if len(params) != 2 {
		return fmt.Errorf("%w, got <%s>", errData, datastring)
	}
	stepCount, err := strconv.Atoi(params[0])
	if err != nil {
		return fmt.Errorf("conversion error: %w", err)
	}
	if stepCount <= 0 {
		return errDataDuration
	}
	duration, err := time.ParseDuration(params[1])
	if err != nil {
		return fmt.Errorf("duration parse error: %w", err)
	}
	if duration <= 0 {
		return errDataDuration
	}
	ds.Steps = stepCount
	ds.Duration = duration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	var result []string
	distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	result = append(result, fmt.Sprintf("Количество шагов: %d.", ds.Steps))
	result = append(result, fmt.Sprintf("Дистанция составила %0.2f км.", distance))
	result = append(result, fmt.Sprintf("Вы сожгли %0.2f ккал.\n", calories))

	return strings.Join(result, "\n"), nil

}
