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
	parts := strings.Split(data, " ")
	if len(parts) != 2 {
		return 0, 0, errors.New("invalid data")
	}
	counter, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, err
	}
	if counter <= 0 {
		return 0, 0, errors.New("invalid data")
	}
	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return 0, 0, err
	}
	return counter, duration, nil
}
func DayActionInfo(data string, weight, height float64) string {
	parts := strings.Split(data, ",")
	step, _ := strconv.Atoi(parts[0])
	if step <= 0 {
		return ""
	}
	duration, _ := time.ParseDuration(parts[1])
	distance := float64(step) * stepLength
	fullDistance := distance / mInKm
	calories, _ := spentcalories.WalkingSpentCalories(step, weight, height, duration)
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.", step, fullDistance, calories)
}
