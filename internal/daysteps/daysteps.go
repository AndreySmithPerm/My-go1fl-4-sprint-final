package daysteps

import (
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
	// Разбиваем строку по пробелам
	parts := strings.Split(data, ",")

	// Проверяем слайс на 2 элемента
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("ожидалось 2 элемента, получено %d", len(parts))
	}

	// Первый элемент
	count, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка числа шагов: %w", err)
	}

	// Второй элемент
	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка длительности прогулки: %w", err)
	}

	if count <= 0 {
		return 0, 0, fmt.Errorf("количество шагов должно быть больше 0")
	}

	if duration <= 0 {
		return 0, 0, fmt.Errorf("продолжительность должна быть больше 0")
	}

	return count, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// Получаем шаги и продолжительность через parsePackage
	steps, duration, err := parsePackage(data)

	if err != nil {
		fmt.Println(err)
		return ""
	}

	// Проверяем кол-во шагов
	if steps <= 0 {
		return ""
	}

	// Получаем дистанцию в метрах
	distanceMeter := float64(steps) * stepLength

	// Получаем дистанцию в км
	distanceKm := distanceMeter / mInKm

	// Получаем потраченные калории
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		fmt.Println(err)
		return ""
	}

	// Формируем строку вывода
	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps,
		distanceKm,
		calories,
	)
}
