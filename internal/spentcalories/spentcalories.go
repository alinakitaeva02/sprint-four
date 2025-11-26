package spentcalories

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	data = strings.ReplaceAll(data, ",", " ")
	training := strings.Split(data, " ")
	if len(training) != 3 {
		return 0, "", 0, fmt.Errorf("неверный формат данных")
	}
	numberOfSteps, err := strconv.Atoi(training[0]) //преобразую кол-во шагов в тип int
	if err != nil {
		return 0, "", 0, fmt.Errorf("не удалось преобразовать количество шагов")
	}

	if numberOfSteps <= 0 {
		return 0, "", 0, fmt.Errorf("количество шагов должно быть больше 0")
	}

	activity := strings.ToLower(strings.TrimSpace(training[1])) //поддержка названий на русском языке
	var activityEn string
	switch activity {
	case "ходьба", "walking":
		activityEn = "walking"
	case "бег", "running":
		activityEn = "running"
	default:
		activityEn = activity
	}

	duration, err := time.ParseDuration(training[2]) // преобразую продолжительность в формат времени
	if err != nil {
		return 0, "", 0, fmt.Errorf("не удалось преобразовать продолжительность прогулки")
	}

	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("продолжительность должна быть больше 0")
	}
	return numberOfSteps, activityEn, duration, nil
}

func distance(steps int, height float64) float64 { //дистанция в км
	stepLeight := height * stepLengthCoefficient
	dist := (float64(steps) * stepLeight) / mInKm
	return dist
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	dist := distance(steps, height)
	hours := duration.Hours()
	return dist / hours
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов должно быть больше 0")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть больше 0")
	}
	if height <= 0 {
		return 0, fmt.Errorf("рост должен быть больше 0")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("продолжительность должна быть больше 0")
	}
	speed := meanSpeed(steps, height, duration)
	minutes := duration.Minutes()
	calories := (weight * speed * minutes) / minInH
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов должно быть больше 0")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть больше 0")
	}
	if height <= 0 {
		return 0, fmt.Errorf("рост должен быть больше 0")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("продолжительность должна быть больше 0")
	}

	speed := meanSpeed(steps, height, duration)
	minutes := duration.Minutes()
	calories := (weight * speed * minutes) / minInH
	return float64(walkingCaloriesCoefficient) * calories, nil
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	numberOfSteps, typeOfActivity, duration, err := parseTraining(data)
	if err != nil {
		return "", err
	}
	dist := distance(numberOfSteps, height)
	speed := meanSpeed(numberOfSteps, height, duration)
	hours := duration.Hours()

	var activityName string
	var calories float64

	switch typeOfActivity {
	case "walking":
		activityName = "Ходьба"
		calories, err = WalkingSpentCalories(numberOfSteps, weight, height, duration)
		if err != nil {
			return "", err
		}
	case "running":
		activityName = "Бег"
		calories, err = RunningSpentCalories(numberOfSteps, weight, height, duration)
		if err != nil {
			return "", err
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activityName, hours, dist, speed, calories)
	return result, nil
}
