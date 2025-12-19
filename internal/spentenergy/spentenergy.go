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
	if duration <= 0 || weight <= 0 || height <= 0 || steps <= 0 {
		return 0, errors.New("Продолжительность, рост и вес должны быть больше нуля")
	}

	meanSpeed := MeanSpeed(steps, height, duration)

	spentCalories := walkingCaloriesCoefficient * (weight * meanSpeed * duration.Minutes()) / minInH

	return spentCalories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if duration <= 0 || weight <= 0 || height <= 0 || steps <= 0 {
		return 0, errors.New("Продолжительность, рост и вес должны быть больше нуля")
	}

	meanSpeed := MeanSpeed(steps, height, duration)

	spentCalories := (weight * meanSpeed * duration.Minutes()) / minInH

	return spentCalories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 || height <= 0 || steps <= 0 {
		return 0
	}

	distance := Distance(steps, height)

	meanSpeed := distance / duration.Hours()

	return meanSpeed
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLength := height * stepLengthCoefficient
	distance := stepLength * float64(steps) / mInKm

	return distance
}
