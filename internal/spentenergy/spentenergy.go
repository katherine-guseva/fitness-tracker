package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("amount of steps should be more than 0")
	}

	if weight <= 0 {
		return 0, errors.New("unacceptable weight value")
	}

	if height <= 0 {
		return 0, errors.New("unacceptable growth value")
	}

	if duration <= 0 {
		return 0, errors.New("duration of training should be more than 0")
	}

	averageSpeed := MeanSpeed(steps, height, duration)

	result := (weight * averageSpeed * duration.Minutes()) / minInH
	result = result * walkingCaloriesCoefficient
	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("amount of steps should be more than 0")
	}

	if weight <= 0 {
		return 0, errors.New("unacceptable weight value")
	}

	if height <= 0 {
		return 0, errors.New("unacceptable growth value")
	}

	if duration <= 0 {
		return 0, errors.New("duration of training should be more than 0")
	}

	averageSpeed := MeanSpeed(steps, height, duration)

	result := (weight * averageSpeed * duration.Minutes()) / minInH
	return result, nil

}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 || steps <= 0 {
		return 0
	}

	dist := Distance(steps, height)
	averageSpeed := dist / duration.Hours()
	return averageSpeed
}

func Distance(steps int, height float64) float64 {
	lengthOfStep := height * stepLengthCoefficient
	result := (lengthOfStep * float64(steps)) / mInKm
	return result
}
