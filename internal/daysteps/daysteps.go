package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// TODO: добавить поля
	personaldata.Personal

	Steps    int
	Duration time.Duration
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	sliceString := strings.Split(datastring, ",")

	if len(sliceString) != 2 {
		return errors.New("Должно быть 2 аргумента в методе Parse")
	}

	numSteps, errSteps := strconv.Atoi(sliceString[0])

	if errSteps != nil {
		return errSteps
	} else if numSteps <= 0 {
		return errors.New("Количество шагов должно быть больше нуля")
	}

	ds.Steps = numSteps

	dur, errDur := time.ParseDuration(sliceString[1])

	if errDur != nil {
		return errDur
	} else if dur <= 0 {
		return errors.New("Продолжительномть должна быть больше нуля")
	}

	ds.Duration = dur

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	calories, errTrainingType := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if errTrainingType != nil {
		return "", errTrainingType
	}

	input := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories)

	return input, nil
}
