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
	//lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию

	// Разделяем строку на слайс
	d := strings.Split(data, ",")

	// Проверяем, что слайс содержит 3 элемента
	if len(d) != 3 {
		return 0, "", 0, fmt.Errorf("ошибка: строка должна содержать три элемента, разделенных запятой")
	}

	// Преобразуем количество шагов в целое число
	steps, err := strconv.Atoi(d[0])
	if err != nil || steps <= 0 {
		if steps <= 0 {
			err = fmt.Errorf("количество шагов должно быть больше 0")
		}
		return 0, "", 0, err
	}

	// Получаем вид активности
	activity := d[1]

	// Преобразовываем время в параметр времени
	duration, err := time.ParseDuration(d[2])
	if err != nil || duration <= 0 {
		if duration <= 0 {
			err = fmt.Errorf("Продолжительность должна быть большее 0")
		}
		return 0, "", 0, err
	}

	// Если всё прошло без ошибок, возвращаем количество шагов, вид активности, продолжительность и nil
	return steps, activity, duration, nil

}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию

	// Рассчитываем длину шага, используя константу
	stepLength := height * stepLengthCoefficient

	// Определяем дистанцию (метров)
	distanceMeters := float64(steps) * stepLength

	// Определяем дистанцию в километрах, используя константу
	distanceKm := distanceMeters / mInKm

	return distanceKm

}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию

	if duration <= 0 {
		return 0
	}

	// Вычисляем дистанцию (километры)
	distanceKm := distance(steps, height)

	// Определяем продолжительность в часах
	durationHours := duration.Hours()

	// Вычисляем среднюю скорость
	meanSpeed := distanceKm / durationHours

	return meanSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию

	// Получаем значения из parseTraining
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	// Рассчитываем дистанцию
	distance := distance(steps, height)

	// Рассчитываем среднюю скорость
	mean := meanSpeed(steps, height, duration)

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
		log.Println(err)
		return "", err
	}

	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activity, duration.Hours(), distance, mean, calories)

	return result, nil

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию

	// Проверяем корректность входных параметров
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("ошибка: все входные параметры должны быть больше нуля")
	}

	// Рассчитываем среднюю скорость
	meanSpeed := meanSpeed(steps, height, duration)

	// Определяем продолжительность в минутах
	durationInMinutes := duration.Minutes()

	// Рассчитываем калории, используя константу
	calories := (weight * meanSpeed * durationInMinutes) / minInH

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию

	// Проверяем корректность входных параметров
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("ошибка: все входные параметры должны быть больше нуля")
	}

	// Рассчитываем среднюю скорость
	meanSpeed := meanSpeed(steps, height, duration)

	// Определяем продолжительность в минутах
	durationInMinutes := duration.Minutes()

	// Рассчитываем калории, используя константу
	calories := (weight * meanSpeed * durationInMinutes) / minInH

	// Умножаем на коэффициент из константы
	calories *= walkingCaloriesCoefficient

	return calories, nil
}
