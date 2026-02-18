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
	// TODO: реализовать функцию

	// Разделяем строку на слайс строк
	r := strings.Split(data, ",")

	// Проверяем, что длина слайса равна 2
	if len(r) != 2 {
		return 0, 0, fmt.Errorf("ошибка: строка должна содержать два элемента, разделенных запятой")
	}

	// Преобразуем количество шагов из слайса в целое число
	steps, err := strconv.Atoi(r[0])
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка при преобразовании количества шагов в int: %w", err)
	}

	// Проверяем, что количество шагов больше 0
	if steps <= 0 {
		return 0, 0, fmt.Errorf("количество шагов должно быть больше 0")
	}

	// Преобразуем время из слайса во параметр времени
	duration, err := time.ParseDuration(r[1])
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка при преобразовании продолжительности в time.Duration: %w", err)
	}

	// Если нет ошибок, возвращаем количество шагов, продолжительность и проверка ошибки
	return steps, duration, nil

}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию

	// Получаем данные: шаги и продолжительность прогулки
	steps, duration, err := parsePackage(data)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return ""
	}

	// Проверяем, что количество шагов больше 0
	if steps <= 0 {
		return ""
	}

	// Вычисляем дистанцию в метрах
	distanceMeters := float64(steps) * stepLength

	// Переводим дистанцию в километры
	distanceKm := distanceMeters / mInKm

	// Вычисляем количество калорий
	calories, _ := spentcalories.WalkingSpentCalories(steps, weight, height, duration)

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.",
		steps, distanceKm, calories)

	return result

}
