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
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	splited := strings.Split(datastring, ",")
	if len(splited) != 3 {
		return errors.New("length of datastring is not 3")

	}
	steps, err1 := strconv.Atoi(splited[0])
	if err1 != nil {
		return fmt.Errorf("%w: steps don't match the format \"678\"", err1)
	}

	if steps <= 0 {
		return errors.New("amount of steps should be more than 0")
	}

	t.Steps = steps

	t.TrainingType = splited[1]

	duration, err2 := time.ParseDuration(splited[2])
	if err2 != nil {
		return fmt.Errorf("%w: duration doesn't match the format \"0h50m\"", err2)
	}
	if duration <= 0 {
		return errors.New("duration should be more than 0")
	}

	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Personal.Height)
	averageSpeed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)
	var calories float64

	switch t.TrainingType {
	case "Бег":
		calories, _ = spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)

	case "Ходьба":

		calories, _ = spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)

	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	message := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, averageSpeed, calories)

	return message, nil
}
