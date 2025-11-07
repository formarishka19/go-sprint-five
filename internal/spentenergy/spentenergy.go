package spentenergy

import (
	"errors"
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

var (
	errDataSteps    = errors.New("dataset error - incorrect steps count")
	errDataDuration = errors.New("dataset error - incorrect duration")
	errWeight       = errors.New("incorrect weight")
	errHeight       = errors.New("incorrect height")
)

func checkArgs(weight, height float64, duration time.Duration, steps int) error {
	if weight <= 0.0 {
		return fmt.Errorf("%w, полученное значение %02.f", errWeight, weight)
	}
	if height <= 0.0 {
		return fmt.Errorf("%w, полученное значение %02.f", errHeight, weight)
	}
	if duration <= 0.0 {
		return fmt.Errorf("%w, полученное значение %d", errDataDuration, duration)
	}
	if steps <= 0 {
		return fmt.Errorf("%w, полученное значение %d", errDataSteps, steps)
	}
	return nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	err := checkArgs(weight, height, duration, steps)
	if err != nil {
		return 0.0, err
	}
	speed := MeanSpeed(steps, height, duration)
	durationMinutes := duration.Minutes()
	return ((weight * speed * durationMinutes) / minInH) * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	err := checkArgs(weight, height, duration, steps)
	if err != nil {
		return 0.0, err
	}
	speed := MeanSpeed(steps, height, duration)
	durationMinutes := duration.Minutes()
	return (weight * speed * durationMinutes) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps < 0 || duration <= 0 {
		return 0
	}
	passedDistance := Distance(steps, height)
	return passedDistance / duration.Hours()

}

func Distance(steps int, height float64) float64 {
	stepSize := height * stepLengthCoefficient
	return float64(steps) * stepSize / mInKm
}
