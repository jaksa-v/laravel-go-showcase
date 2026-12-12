package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/events"
	"app/jobs"
	"app/listeners"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestRequestingAReportQueuesAJob(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("user", user))
	queued := queuetest.New(client)

	client.ActingAs(&user).Post(fmt.Sprintf("/projects/%d/report", project.ID), nil).AssertRedirect("/")

	queued.AssertPushed(func(job queuetest.Job[jobs.SendProjectReport]) bool {
		return job.Job.Project.ID == project.ID
	})
}

func TestTheProjectReportEmailsTheOwner(t *testing.T) {
	client := tests.New(t)
	project := client.Create(factories.Project)
	client.Create(factories.Task.For("project", project), func(task *models.Task) { task.Title = "Ship it" })
	client.Create(factories.Task.For("project", project).State(factories.CompletedTask))
	emails := mailtest.New(client)

	client.Attempt(jobs.SendProjectReport{Project: project}).AssertSucceeded()

	emails.AssertSent(func(m mails.ProjectReport, email *mail.Email) bool {
		return len(m.Open) == 1 && m.Completed == 1 && strings.Contains(email.HTML, "Ship it") &&
			strings.Contains(email.HTML, "1 open task,")
	})
}

func TestOverdueRemindersGoToEachOwnerOnce(t *testing.T) {
	client := tests.New(t)
	overdue := factories.DueOn(date.Today(client.Context()).AddDays(-1))
	project := client.Create(factories.Project)
	client.CreateMany(2, factories.Task.For("project", project).State(overdue))
	client.Create(factories.Task.State(overdue))
	client.Create(factories.Task.For("project", project))
	emails := mailtest.New(client)

	client.Attempt(jobs.SendOverdueReminders{}).AssertSucceeded()

	emails.AssertQueuedTimes[mails.OverdueReminder](2)
	emails.AssertQueued(func(m mails.OverdueReminder, _ mail.QueuedEmail) bool {
		return m.User.ID == project.UserID && len(m.Tasks) == 2
	})
	emails.AssertQueued(func(m mails.OverdueReminder, _ mail.QueuedEmail) bool {
		return m.Build().Subject == "You have 1 overdue task"
	})
}

func TestFinishingTheLastTaskCelebrates(t *testing.T) {
	client := tests.New(t)
	project := client.Create(factories.Project)
	last := client.Create(factories.Task.For("project", project).State(factories.CompletedTask))
	emails := mailtest.New(client)

	err := listeners.CelebrateFinishedProject(client.Context(), events.TaskCompleted{TaskID: last.ID, ProjectID: project.ID})
	if err != nil {
		t.Fatal(err)
	}

	emails.AssertQueued(func(m mails.ProjectFinished, _ mail.QueuedEmail) bool {
		return m.Project.ID == project.ID
	})
}

func TestUnfinishedProjectsAreNotCelebrated(t *testing.T) {
	client := tests.New(t)
	project := client.Create(factories.Project)
	done := client.Create(factories.Task.For("project", project).State(factories.CompletedTask))
	client.Create(factories.Task.For("project", project))
	emails := mailtest.New(client)

	err := listeners.CelebrateFinishedProject(client.Context(), events.TaskCompleted{TaskID: done.ID, ProjectID: project.ID})
	if err != nil {
		t.Fatal(err)
	}

	emails.AssertNothingSent()
}
