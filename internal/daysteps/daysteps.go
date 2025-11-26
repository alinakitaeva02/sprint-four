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
	data = strings.ReplaceAll(data, ",", " ")
	slice := strings.Split(data, " ") //делим строку на слайс
	if len(slice) != 2 {
		return 0, 0, fmt.Errorf("неверный формат данных")
	}
	numberOfSteps, err := strconv.Atoi(slice[0]) //преобразую кол-во шагов в тип int
	if err != nil {
		return 0, 0, fmt.Errorf("не удалось преобразовать количество шагов")
	}
	if numberOfSteps <= 0 {
		return 0, 0, fmt.Errorf("количество шагов не может быть отрицательным") //проверка, что кол-во шагов не равно 0
	}

	duration, err := time.ParseDuration(slice[1]) // преобразую продолжительность в формат времени
	if err != nil {
		return 0, 0, fmt.Errorf("не удалось преобразовать продолжительность прогулки")
	}
	if duration <= 0 {
		return 0, 0, fmt.Errorf("продолжительность должна быть больше 0")
	}

	return numberOfSteps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	numberOfSteps, duration, err := parsePackage(data) //получаем данные о количестве шагов и продолжительности прогулки
	if err != nil {
		log.Println(err)
		return ""
	}

	distanceM := float64(numberOfSteps) * stepLength                                             //расчет дистанции в метрах
	distanceKm := distanceM / mInKm                                                              //расчет дистанции в километрах
	calories, err := spentcalories.WalkingSpentCalories(numberOfSteps, weight, height, duration) //расчет каллорий
	if err != nil {
		log.Println(err)
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", numberOfSteps, distanceKm, calories)
}
