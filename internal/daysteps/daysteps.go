package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	separate := strings.SplitN(data, ",", 2)
	if len(separate) != 2 {
		err := errors.New("Передан не верный формат: ожидались две части разделенные запятой.")
		log.Println(err)
		return 0, 0, err
	}

	stepsRaw := separate[0]
	durRaw := separate[1]

	if strings.TrimSpace(stepsRaw) != stepsRaw {
		err := fmt.Errorf("некорректный формат шагов: %q", stepsRaw)
		log.Println(err)
		return 0, 0, err
	}

	if strings.TrimSpace(durRaw) != durRaw {
		err := fmt.Errorf("некорректный формат длительности: %q", durRaw)
		log.Println(err)
		return 0, 0, err
	}

	userSteps, err := strconv.Atoi(stepsRaw)
	if err != nil {
		log.Printf("ошибка преобразования числа %q: %v", stepsRaw, err)
		return 0, 0, fmt.Errorf("ошибка преобразования числа %q: %w", stepsRaw, err)
	}

	if userSteps <= 0 {
		err := fmt.Errorf("количество шагов должно быть положительным, получено %d", userSteps)
		log.Println(err)
		return 0, 0, err
	}

	duration, err := time.ParseDuration(durRaw)
	if err != nil {
		log.Printf("ошибка парсинга длительности %q: %v", durRaw, err)
		return 0, 0, fmt.Errorf("ошибка парсинга длительности %q: %w", durRaw, err)
	}
	
	if duration <= 0 {
		err := fmt.Errorf("продолжительность должна быть положительной, получено %s", durRaw)
		log.Println(err)
		return 0, 0, err
	}

	return userSteps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		fmt.Println(err)
		return ""
	}

	distanceM := float64(steps) * stepLength
	distanceKm := distanceM / mInKm

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		fmt.Println(err)
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps, distanceKm, calories)
}
