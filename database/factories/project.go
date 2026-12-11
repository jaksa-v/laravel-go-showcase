package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Project = factory.New(func(fake *factory.Faker) models.Project {
	return models.Project{
		Name:        fake.Words(3),
		Description: new(fake.Paragraph()),
	}
}).For("user", User)

func Archived(fake *factory.Faker, project *models.Project) {
	project.ArchivedAt = new(fake.Now())
}
