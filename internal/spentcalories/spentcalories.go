package spentcalories

import (
	"errors"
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
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		err := errors.New("неверный формат строки: ожидается три части, разделённых запятой")
		log.Println(err)
		return 0, "", 0, err
	}

	stepsStr := strings.TrimSpace(parts[0])
	activity := strings.TrimSpace(parts[1])
	durationStr := strings.TrimSpace(parts[2])

	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		log.Println(err)
		return 0, "", 0, err
	}

	if steps <= 0 {
		err := fmt.Errorf("количество шагов должно быть положительным, получено %d", steps)
		log.Println(err)
		return 0, "", 0, err
	}

	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		log.Println(err)
		return 0, "", 0, err
	}

	if duration <= 0 {
		err := fmt.Errorf("продолжительность должна быть положительной, получено %s", durationStr)
		log.Println(err)
		return 0, "", 0, err
	}

	return steps, activity, duration, nil
}

func distance(steps int, height float64) float64 {
	stepLeinght := height * stepLengthCoefficient

	dist := (float64(steps) * stepLeinght) / mInKm

	return dist
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	dist := distance(steps, height)

	hours := duration.Hours()

	if hours == 0 {
		return 0
	}

	return dist / hours
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	dist := distance(steps, height)
	speed := meanSpeed(steps, height, duration)

	var calories float64
	var caloriesErr error

	switch activity {
	case "Бег":
		calories, caloriesErr = RunningSpentCalories(steps, weight, height, duration)
	case "Ходьба":
		calories, caloriesErr = WalkingSpentCalories(steps, weight, height, duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", activity)
	}

	if caloriesErr != nil {
		return "", caloriesErr
	}

	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activity, duration.Hours(), dist, speed, calories)

	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть положительным")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть положительным")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть положительным")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть положительной")
	}
	speed := meanSpeed(steps, height, duration)

	durationMin := duration.Minutes()

	calories := (weight * speed * durationMin) / minInH

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		err := errors.New("количество шагов должно быть положительным")
		log.Println(err)
		return 0, err
	}
	if weight <= 0 {
		err := errors.New("вес должен быть положительным")
		log.Println(err)
		return 0, err
	}
	if height <= 0 {
		err := errors.New("рост должен быть положительным")
		log.Println(err)
		return 0, err
	}
	if duration <= 0 {
		err := errors.New("продолжительность должна быть положительной")
		log.Println(err)
		return 0, err
	}

	speed := meanSpeed(steps, height, duration)

	durationMin := duration.Minutes()

	baseCalories := (weight * speed * durationMin) / minInH

	calories := baseCalories * walkingCaloriesCoefficient

	return calories, nil
}
