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
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	splited := strings.Split(datastring, ",")
	if len(splited) != 2 {
		return errors.New("length of datastring is not 2")
	}
	steps, err1 := strconv.Atoi(splited[0])
	if err1 != nil {
		return fmt.Errorf("%w: steps don't match the format \"678\"", err1)
	}

	if steps <= 0 {
		return errors.New("amount of steps should be more than 0")
	}

	ds.Steps = steps

	duration, err2 := time.ParseDuration(splited[1])
	if err2 != nil {
		return fmt.Errorf("%w: duration doesn't match the format \"0h50m\"", err2)
	}

	if duration <= 0 {
		return errors.New("duration should be more than 0")
	}

	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories)
	return result, nil
}
