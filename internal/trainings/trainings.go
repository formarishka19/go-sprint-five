package trainings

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
	errDataSteps    = errors.New("dataset error - incorrect steps count")
	errDataDuration = errors.New("dataset error - incorrect duration")
	errTypeTraining = errors.New("неизвестный тип тренировки")
	walking         = "Ходьба"
	running         = "Бег"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	params := strings.Split(datastring, ",")
	if len(params) != 3 {
		return fmt.Errorf("%w, got <%s>", errData, datastring)
	}
	stepCount, err := strconv.Atoi(params[0])
	if err != nil || stepCount <= 0 {
		return fmt.Errorf("%w, got <%s>", errDataSteps, params[0])
	}
	t.Steps = stepCount
	duration, err := time.ParseDuration(params[2])
	if err != nil || duration <= 0 {
		return fmt.Errorf("%w, got <%s>", errDataDuration, params[1])
	}
	t.Duration = duration
	t.TrainingType = params[1]
	return nil
}

func (t Training) ActionInfo() (string, error) {
	var result []string
	var calories float64
	var err error
	distance := spentenergy.Distance(t.Steps, t.Personal.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)
	switch t.TrainingType {
	case running:
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
	case walking:
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
	default:
		return "", errTypeTraining
	}
	if err != nil {
		return "", err
	}

	result = append(result, fmt.Sprintf("Тип тренировки: %s", t.TrainingType))
	result = append(result, fmt.Sprintf("Длительность: %s ч.", strconv.FormatFloat(t.Duration.Minutes()/60, 'f', 2, 64)))
	result = append(result, fmt.Sprintf("Дистанция: %s км.", strconv.FormatFloat(distance, 'f', 2, 64)))
	result = append(result, fmt.Sprintf("Скорость: %s км/ч", strconv.FormatFloat(speed, 'f', 2, 64)))
	result = append(result, fmt.Sprintf("Сожгли калорий: %s\n", strconv.FormatFloat(calories, 'f', 2, 64)))
	return fmt.Sprint(strings.Join(result, "\n")), nil
}
