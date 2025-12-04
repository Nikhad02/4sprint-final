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
	if data == "" {
		return 0, 0, errors.New("invalid data")
	}
	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return 0, 0, errors.New("invalid data")
	}
	counterStr := parts[0]
	durationStr := parts[1]
	if strings.Contains(counterStr, " ") || strings.Contains(durationStr, " ") {
		return 0, 0, errors.New("invalid data")
	}
	counter, err := strconv.Atoi(counterStr)
	if err != nil || counter <= 0 {
		return 0, 0, errors.New("invalid data")
	}
	duration, err := time.ParseDuration(durationStr)
	if err != nil || duration <= 0 {
		return 0, 0, errors.New("invalid data")
	}
	return counter, duration, nil
}
func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Printf("ошибка парсинга данных: %v", err)
		return ""
	}
	distance := float64(steps) * stepLength
	fullDistance := distance / mInKm
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, fullDistance, calories)
}
