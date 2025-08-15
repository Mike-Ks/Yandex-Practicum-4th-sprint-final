package spentcalories

import (
	"fmt"
	"log"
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
	slice := strings.Split(data, ",")
	if len(slice) != 3 {
		return 0, "", 0, fmt.Errorf("ожидалось 3 элемента, получено %d", len(slice))
	}

	steps, err := strconv.Atoi(slice[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("error converting steps: %w", err)
	}
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("error, steps <= 0 ")
	}

	duration, err := time.ParseDuration(slice[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("error parsing duration: %w", err)
	}
	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("error, duration <= 0 ")
	}

	return steps, slice[1], duration, nil
}

func distance(steps int, height float64) float64 {
	return float64(steps) * height * stepLengthCoefficient / float64(mInKm)
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= time.Duration(0) {
		return 0
	}

	dist := distance(steps, height)
	return dist / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activityType, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	var spentCalories float64
	dist := distance(steps, height)
	avgSpeed := meanSpeed(steps, height, duration)
	switch activityType {
	case "Ходьба":
		spentCalories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	case "Бег":
		spentCalories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activityType, duration.Hours(), dist, avgSpeed, spentCalories), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= time.Duration(0) {
		return 0, fmt.Errorf("input error: steps, weight, height, duration must be > 0")
	}

	avgSpeed := meanSpeed(steps, height, duration)

	return weight * avgSpeed * duration.Minutes() / float64(minInH), nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= time.Duration(0) {
		return 0, fmt.Errorf("input error: steps, weight, height, duration must be > 0")
	}

	avgSpeed := meanSpeed(steps, height, duration)

	return (weight * avgSpeed * duration.Minutes() / float64(minInH)) * walkingCaloriesCoefficient, nil
}
