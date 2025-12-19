package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	// TODO: добавить поля
	personaldata.Personal
	Steps        int
	TrainingType string
	Duration     time.Duration
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	sliceString := strings.Split(datastring, ",")

	if len(sliceString) != 3 {
		return errors.New("Должно быть 3 аргумента в функции Parse")
	}

	numSteps, errSteps := strconv.Atoi(sliceString[0])

	if errSteps != nil {
		return errSteps
	} else if numSteps <= 0 {
		return errors.New("Количество шагов должно быть больше нуля")
	}

	t.Steps = numSteps
	t.TrainingType = sliceString[1]

	dur, errDur := time.ParseDuration(sliceString[2])

	if errDur != nil {
		return errDur
	} else if dur <= 0 {
		return errors.New("Продолжительномть должна быть больше нуля")
	}

	t.Duration = dur

	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	var calories float64
	var errTrainingType error

	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	if t.TrainingType == "Ходьба" {
		calories, errTrainingType = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if errTrainingType != nil {
			return "Ошибка расчёта калорий", errTrainingType
		}
	} else if t.TrainingType == "Бег" {
		calories, errTrainingType = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if errTrainingType != nil {
			return "Ошибка расчёта калорий", errTrainingType
		}
	} else {
		return "", errors.New("неизвестный тип тренировки")
	}

	input := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, meanSpeed, calories)

	return input, nil
}
