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
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("шагов должно быть больше 0")
	}
	if weight <= 0 || height <= 0 {
		return 0, errors.New("данные пользователя введены некорректно!")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть больше нуля!")
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	minutes := duration.Minutes()
	spentCaloriesWithoutCoef := (weight * meanSpeed * minutes) / minInH
	return spentCaloriesWithoutCoef * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("шагов должно быть больше 0")
	}
	if weight <= 0 || height <= 0 {
		return 0, errors.New("данные пользователя введены некорректно!")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть больше нуля!")
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	minutes := duration.Minutes()
	return (weight * meanSpeed * minutes / minInH), nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 || steps <= 0 {
		return 0
	}
	distanceDone := Distance(steps, height)
	spentHours := duration.Hours()
	return distanceDone / spentHours
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	if steps <= 0 || height <= 0 {
		return 0
	}
	distance := 0.00
	stepLenght := height * stepLengthCoefficient
	distance = float64(steps) * stepLenght / float64(mInKm)
	return distance
}
