package daysteps

import (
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
	// 1. Разделить строку на слайс строк
	parts := strings.Split(data, ",")

	// 2. Проверить, чтобы длина слайса была равна 2
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("input slice length !=2, expected steps,duration")
	}

	// 3. Преобразовать первый элемент слайса (количество шагов) в тип int.
	// Обработать возможные ошибки.
	// При их возникновении из функции вернуть 0 шагов, 0 продолжительность и ошибку.
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, fmt.Errorf("error converting slice of steps to int")
	}

	// 4. Проверить: количество шагов должно быть больше 0. Если это не так, вернуть нули и ошибку.
	if steps <= 0 {
		return 0, 0, fmt.Errorf("expected steps >0")
	}

	// 5. Преобразовать второй элемент слайса в time.Duration.
	// В пакете time есть метод для парсинга строки в time.Duration.
	// Обработать возможные ошибки.
	// При их возникновении из функции вернуть 0 шагов, 0 продолжительность и ошибку.
	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return 0, 0, fmt.Errorf("error parsing duration")
	}
	if duration <= 0 {
		return 0, 0, fmt.Errorf("expected duration >0")
	}
	// 6. Если всё прошло без ошибок, верните количество шагов, продолжительность и nil (для ошибки).
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {

	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Printf("%v", err)
		return ""
	}

	if steps <= 0 {
		return ""
	}

	dist := float64(steps) * stepLength
	distKm := dist / float64(mInKm)

	calSpent, _ := spentcalories.WalkingSpentCalories(steps, weight, height, duration)

	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distKm, calSpent)
}
