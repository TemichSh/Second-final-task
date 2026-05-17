package daysteps

import (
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
	data := strings.Split(datastring, ",")
	if len(data) != 2 {
		return fmt.Errorf("неккоректный формат данных:  %q", datastring)
	}

	steps, err := strconv.Atoi(data[0])
	if err != nil {
		return fmt.Errorf("ошибка преобразования количества шагов: %w", err)
	}

	if steps <= 0 {
		return fmt.Errorf("количество шагов должно быть больше нуля")
	}

	dura, err := time.ParseDuration(data[1])
	if err != nil {
		return fmt.Errorf("ошибка преобразования времени: %w", err)
	}

	if dura <= 0 {
		return fmt.Errorf("продолжительность не должна быть отрицательной")
	}

	ds.Steps = steps
	ds.Duration = dura

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	dist := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("ошибка раасчета калорий: %w", err)
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, dist, calories), nil
}
