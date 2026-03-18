package daysteps

import (
	"errors"
	"fmt"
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
		return 0, 0, errors.New("Передан не верный формат: ожидались две части разделенные запятой.")
	}
	steps := strings.TrimSpace(separate[0])
	dur := strings.TrimSpace(separate[1])

	userSteps, err := strconv.Atoi(steps)
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка преобразования числа %q: %w", steps, err)
	}
	if userSteps <= 0 {
		return 0, 0, fmt.Errorf("количество шагов должно быть положительным, получено %d", userSteps)
	}

	duration, err := time.ParseDuration(dur)
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка парсинга длительности %q: %w", duration, err)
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

	call := spentcalories.WalkingSpentCalories(distanceKm, duration, weight, height)

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps, distanceKm, call)
}
