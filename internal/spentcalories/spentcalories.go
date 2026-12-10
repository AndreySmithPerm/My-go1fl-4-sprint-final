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
	// Разбиваем строку по запятым
	parts := strings.Split(data, ",")

	// Проверяем слайс на 3 элемента
	if len(parts) != 3 {
		return 0, "", 0, fmt.Errorf("ожидалось 3 элемента, получено %d", len(parts))
	}

	// Первый элемент
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка числа шагов: %w", err)
	}

	// Проверяем шаги, должно быть больше "0"
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("количество шагов должно быть больше 0")
	}

	// Второй элемент
	typeActivity := parts[1]

	// Третий элемент
	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка длительности прогулки: %w", err)
	}

	// Проверяем продолжительность, должна быть больше "0"
	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("продолжительность должна быть больше 0")
	}

	return steps, typeActivity, duration, nil
}

func distance(steps int, height float64) float64 {

	count := float64(steps)

	// Вычисляем длину шага
	stepLength := stepLengthCoefficient * height

	// Вычисляем дистанцию
	distanceKm := count * stepLength / mInKm

	return distanceKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// Проверяем продолжительность
	if duration <= 0 {
		return 0
	}

	speed := distance(steps, height) / duration.Hours()

	return speed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// получаем данные из строки data
	steps, activity, duration, err := parseTraining(data)

	if err != nil {
		log.Println(err)
		return "", err
	}

	// Проверяем вес и рост на корректность
	if weight <= 0 || height <= 0 {
		return "", fmt.Errorf("проверте данные на корректность")
	}

	if weight > 300 || height > 3 {
		return "", fmt.Errorf("проверте вес и рост на корректность")
	}

	// Проверяем шаги и продолжительность на корректрность
	if steps <= 0 || duration <= 0 {
		return "", fmt.Errorf("проверте значение количсества шагов и продолжительноти, они должны быть больше 0")
	}

	var calories float64

	switch activity {
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	if err != nil {
		return "", err
	}

	// Рассчитываем дистанцию и скорость
	dist := distance(steps, height)
	speed := meanSpeed(steps, height, duration)

	// Составляем строку вывода
	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activity, duration.Hours(), dist, speed, calories)

	return result, nil

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверяем вес и рост на корректность
	if weight <= 0 || height <= 0 || duration <= 0 || steps <= 0 {
		return 0, fmt.Errorf("проверте данные на корректность")
	}

	if weight > 300 || height > 3 {
		return 0, fmt.Errorf("проверте вес и рост на корректность")
	}

	calories := (weight * meanSpeed(steps, height, duration) * duration.Minutes()) / minInH

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверяем вес и рост на корректность
	if weight <= 0 || height <= 0 || duration <= 0 || steps <= 0 {
		return 0, fmt.Errorf("проверте данные на корректность")
	}

	if weight > 300 || height > 3 {
		return 0, fmt.Errorf("проверте вес и рост на корректность")
	}

	calories := ((weight * meanSpeed(steps, height, duration) * duration.Minutes()) / minInH) * walkingCaloriesCoefficient

	return calories, nil
}
