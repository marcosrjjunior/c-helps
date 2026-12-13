package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2014_10_12_000000_create_users_table", Run: createUsersTable},
	{Name: "2015_09_24_225125_create_questions_table", Run: createQuestionsTable},
	{Name: "2015_09_24_225757_create_answers_table", Run: createAnswersTable},
	{Name: "2015_09_24_232030_create_tags_table", Run: createTagsTable},
}
