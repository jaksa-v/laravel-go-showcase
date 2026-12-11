package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/date"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	user, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
	})
	if err != nil {
		return err
	}

	projects, err := factories.Project.For("user", user).CreateMany(ctx, 3)
	if err != nil {
		return err
	}

	tags, err := factories.Tag.CreateMany(ctx, 5)
	if err != nil {
		return err
	}

	overdue := factories.DueOn(date.Today(ctx).AddDays(-3))

	for i, project := range projects {
		tasks := factories.Task.For("project", project)

		if _, err := tasks.State(factories.DueSoon).Attach("tags", tags[i], tags[i+1]).CreateMany(ctx, 4); err != nil {
			return err
		}
		if _, err := tasks.State(factories.CompletedTask).CreateMany(ctx, 2); err != nil {
			return err
		}
		if _, err := tasks.State(overdue).Create(ctx); err != nil {
			return err
		}
	}

	_, err = factories.Project.For("user", user).State(factories.Archived).Create(ctx)

	return err
}
