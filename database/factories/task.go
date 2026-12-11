package factories

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/models"
)

var Task = factory.New(func(fake *factory.Faker) models.Task {
	return models.Task{
		Title:    fake.Sentence(),
		Priority: fake.Pick(models.Priorities...),
	}
}).For("project", Project)

func DueSoon(fake *factory.Faker, task *models.Task) {
	task.DueOn = new(fake.FutureDate(14 * 24 * time.Hour))
}

func CompletedTask(fake *factory.Faker, task *models.Task) {
	task.CompletedAt = new(fake.Now())
}

func DueOn(day date.Date) func(*factory.Faker, *models.Task) {
	return func(_ *factory.Faker, task *models.Task) {
		task.DueOn = &day
	}
}
