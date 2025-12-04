package spentcalories

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	if data == "" {
		return 0, "", 0, errors.New("invalid data")
	}

	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, errors.New("invalid data")
	}

	stepsStr := strings.TrimSpace(parts[0])
	activity := strings.TrimSpace(parts[1])
	durationStr := strings.TrimSpace(parts[2])

	if stepsStr == "" || activity == "" || durationStr == "" {
		return 0, "", 0, errors.New("invalid data")
	}

	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return 0, "", 0, errors.New("invalid data")
	}
	if steps <= 0 {
		return 0, "", 0, errors.New("invalid data")
	}

	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return 0, "", 0, errors.New("invalid data")
	}
	if duration <= 0 {
		return 0, "", 0, errors.New("invalid data")
	}

	return steps, activity, duration, nil
}

func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	stepsDistance := float64(steps) * float64(stepLength)
	fullDistance := stepsDistance / mInKm
	return fullDistance
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	distance := distance(steps, height)
	hours := duration.Hours()
	if hours == 0 {
		return 0
	}
	averageSpeed := distance / hours
	return averageSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		return "", fmt.Errorf("ошибка парсинга данных: %w", err)
	}
	switch strings.ToLower(activity) {
	case "бег":
		distance := distance(steps, height)
		speed := meanSpeed(steps, height, duration)
		calories, err := RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		result := fmt.Sprintf(
			"Тип тренировки: %s\n"+
				"Длительность: %.2f ч.\n"+
				"Дистанция: %.2f км.\n"+
				"Скорость: %.2f км/ч\n"+
				"Сожгли калорий: %.2f\n",
			activity,
			duration.Hours(), // Длительность в часах
			distance,         // Дистанция в км (предполагаем, что distance в метрах)
			speed,            // Скорость в км/ч
			calories,
		)
		return result, nil
	case "ходьба":
		distance := distance(steps, height)
		speed := meanSpeed(steps, height, duration)
		calories, err := WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		result := fmt.Sprintf(
			"Тип тренировки: %s\n"+
				"Длительность: %.2f ч.\n"+
				"Дистанция: %.2f км.\n"+
				"Скорость: %.2f км/ч\n"+
				"Сожгли калорий: %.2f\n",
			activity,
			duration.Hours(), // Длительность в часах
			distance,         // Дистанция в км (предполагаем, что distance в метрах)
			speed,            // Скорость в км/ч
			calories,
		)
		return result, nil
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if weight <= 0 || height <= 0 {
		return 0, errors.New("invalid data")
	}
	if steps <= 0 {
		return 0, errors.New("invalid data")
	}
	if duration <= 0 {
		return 0, errors.New("invalid data")
	}
	meanSpeed := meanSpeed(steps, height, duration)
	minutes := duration.Minutes()
	caloriesBurned := weight * meanSpeed * minutes
	energyTotal := caloriesBurned / minInH
	return energyTotal, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if weight <= 0 || height <= 0 {
		return 0, errors.New("invalid data")
	}
	if steps <= 0 {
		return 0, errors.New("invalid data")
	}
	if duration <= 0 {
		return 0, errors.New("invalid data")
	}
	meanSpeed := meanSpeed(steps, height, duration)
	minutes := duration.Minutes()
	unadjustedCalories := (weight * meanSpeed * minutes) / minInH
	caloriesBurned := unadjustedCalories * walkingCaloriesCoefficient

	return caloriesBurned, nil
}
