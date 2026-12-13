package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

type seedAnswer struct {
	By    string
	Text  string
	Votes []string
}

type seedQuestion struct {
	By      string
	Title   string
	Text    string
	Tags    []string
	Answers []seedAnswer
}

var people = []struct{ Name, Nickname string }{
	{"Ana Souza", "anasouza"},
	{"James Carter", "jcarter"},
	{"Priya Patel", "priyap"},
	{"Liam O'Brien", "liamob"},
	{"Mei Tanaka", "meitanaka"},
	{"Daniel Kim", "dkim"},
}

var questions = []seedQuestion{
	{
		By:    "dkim",
		Title: "Goroutines pile up in our worker after the first failed job",
		Text:  "Our worker fans jobs out with errgroup and sends results on an unbuffered channel. Everything looks fine until one job fails. After that, memory keeps growing and pprof shows thousands of goroutines blocked on \"chan send\". The errgroup returns the error correctly, so why are the other goroutines never finishing?",
		Tags:  []string{"go", "concurrency"},
		Answers: []seedAnswer{
			{
				By:    "jcarter",
				Text:  "When the first job fails, whoever reads the results channel stops reading and returns the error. The other goroutines are still trying to send their results, and with an unbuffered channel nobody will ever receive them, so they block forever.\n\nUse the context from errgroup.WithContext, which is cancelled on the first error, and never send without also watching it:\n\n    select {\n    case results <- result:\n    case <-ctx.Done():\n        return ctx.Err()\n    }\n\nA buffered channel sized to the number of jobs also works, but the select keeps the goroutines from doing useless work after a failure.",
				Votes: []string{"dkim", "priyap", "liamob"},
			},
			{
				By:    "meitanaka",
				Text:  "To catch this kind of leak earlier, add go.uber.org/goleak to the worker's tests. It fails the test if goroutines are still running when it ends.",
				Votes: []string{"dkim"},
			},
		},
	},
	{
		By:    "meitanaka",
		Title: "Postgres ignores our partial index after a few executions of the same query",
		Text:  "We have a partial index on jobs (created_at) WHERE status = 'pending'. The query uses it when I run it in psql, but from the app it does a sequential scan after the first few calls. The app uses prepared statements and passes status as a parameter. What changes after the first executions?",
		Tags:  []string{"postgres", "performance"},
		Answers: []seedAnswer{
			{
				By:    "dkim",
				Text:  "Postgres plans the first five executions of a prepared statement with the actual parameter values (custom plans). After that it may switch to a generic plan that has to work for any value of $1. A generic plan can't prove that status = $1 matches the index's WHERE status = 'pending', so the partial index is no longer an option.\n\nWrite the literal into the query (status = 'pending') since it never changes, or set plan_cache_mode = force_custom_plan for that query's session. You can confirm it with EXPLAIN on an EXECUTE after the sixth run.",
				Votes: []string{"meitanaka", "anasouza", "jcarter", "liamob"},
			},
		},
	},
	{
		By:    "liamob",
		Title: "Deadlocks when two requests update the same set of rows",
		Text:  "Two endpoints update stock for the items in an order, inside a transaction. Under load we get \"deadlock detected\" a few times an hour. Both do the same kind of update, just for different orders that share some items. How do we get rid of them?",
		Tags:  []string{"postgres", "transactions"},
		Answers: []seedAnswer{
			{
				By:    "priyap",
				Text:  "It's almost always lock order. Request A locks item 3 and then wants item 7, while request B already holds 7 and wants 3. Each waits for the other.\n\nAlways lock rows in the same order, for example by sorting the item IDs before updating, or by locking them up front with SELECT ... FROM items WHERE id = ANY($1) ORDER BY id FOR UPDATE. Keep the transaction short too: no HTTP calls while you hold the locks.",
				Votes: []string{"liamob", "dkim", "meitanaka"},
			},
			{
				By:    "jcarter",
				Text:  "Even with consistent ordering, retry the transaction once or twice when you get SQLSTATE 40P01 (deadlock) or 40001 (serialization failure). Postgres cancels one of the two transactions, and retrying it is safe if the whole unit of work is inside the transaction.",
				Votes: []string{"liamob"},
			},
		},
	},
	{
		By:    "anasouza",
		Title: "Lost updates on a counter even though we use a transaction",
		Text:  "When someone votes, we read the answer's points, add one in Go, and save it, all inside a transaction. With concurrent votes we still lose some of them. I thought the transaction would prevent this?",
		Tags:  []string{"postgres", "transactions", "go"},
		Answers: []seedAnswer{
			{
				By:    "liamob",
				Text:  "A transaction at the default READ COMMITTED level doesn't stop two transactions from reading the same value. Both read 10, both write 11, and one vote is gone.\n\nLet the database do the arithmetic: UPDATE answers SET points = points + 1 WHERE id = $1. The second UPDATE waits for the first one's row lock and then re-reads the row, so neither increment is lost. If you really need to read the value first, read it with SELECT ... FOR UPDATE.",
				Votes: []string{"anasouza", "priyap", "dkim", "jcarter"},
			},
			{
				By:    "meitanaka",
				Text:  "Switching to SERIALIZABLE would also catch it, but then one of the conflicting transactions fails with a serialization error and you need retry logic everywhere. For a counter, the atomic UPDATE is simpler.",
				Votes: []string{"anasouza"},
			},
		},
	},
	{
		By:    "jcarter",
		Title: "Why is my function's error not nil when it returned a nil pointer?",
		Text:  "validate() returns *ValidationError, and it returns nil when everything is fine. The caller does err := validate(); if err != nil { ... } with err declared as error, and the check is true even for valid input. Printing err shows <nil>. What's going on?",
		Tags:  []string{"go", "errors"},
		Answers: []seedAnswer{
			{
				By:    "anasouza",
				Text:  "An interface value is only nil when both its type and its value are nil. When a nil *ValidationError is stored in an error, the interface holds the type *ValidationError and a nil pointer, so it isn't equal to nil, even though printing it shows <nil>.\n\nMake the function's return type error, and return a literal nil on success. Don't return typed pointers through an error interface.",
				Votes: []string{"jcarter", "meitanaka", "dkim"},
			},
		},
	},
	{
		By:    "priyap",
		Title: "setInterval inside useEffect always sees the first value of state",
		Text:  "I have a timer that increments a counter every second with setInterval inside a useEffect with an empty dependency array. The counter goes from 0 to 1 and then stays at 1. If I add count to the dependencies it works, but the interval is torn down and recreated every second. What's the right fix?",
		Tags:  []string{"react", "hooks"},
		Answers: []seedAnswer{
			{
				By:    "anasouza",
				Text:  "The interval's callback closes over count from the first render, so it keeps doing setCount(0 + 1). Use the updater form, which always receives the latest value:\n\n    setCount((c) => c + 1)\n\nThen the empty dependency array is correct: the interval is created once and never needs to read count itself.",
				Votes: []string{"priyap", "liamob"},
			},
			{
				By:    "jcarter",
				Text:  "If the callback needs to read the latest props or state rather than just update state, wrap that logic in useEffectEvent (stable since React 19.2). The effect keeps its interval, and the event function always sees current values without being a dependency.",
				Votes: []string{"priyap"},
			},
		},
	},
	{
		By:    "meitanaka",
		Title: "Rebasing a long-lived branch makes me resolve the same conflicts again and again",
		Text:  "Our feature branch has about 40 commits and has to be rebased on main every few days. Each time I fix the same conflicts in the same files, often several times in one rebase. Is there a way to make Git remember my resolutions?",
		Tags:  []string{"git"},
		Answers: []seedAnswer{
			{
				By:    "dkim",
				Text:  "Turn on rerere (\"reuse recorded resolution\"):\n\n    git config --global rerere.enabled true\n\nGit records how you resolved each conflict and applies the same resolution automatically the next time the same conflict appears. Check the result with git diff before continuing, since it reuses the resolution without asking.",
				Votes: []string{"meitanaka", "jcarter", "anasouza"},
			},
			{
				By:    "priyap",
				Text:  "Also consider squashing the branch's fixup commits before rebasing (git rebase -i main, then mark them fixup). Fewer commits means fewer places for the same conflict to show up. And if you stack branches on top of each other, git rebase --update-refs moves all of them in one go.",
				Votes: []string{"meitanaka"},
			},
		},
	},
	{
		By:    "liamob",
		Title: "Payment webhooks occasionally create duplicate orders",
		Text:  "Our payment provider retries webhooks when it doesn't get a 2xx in time. A few times a week the same event is processed twice and we create two orders. We check whether the order exists before creating it, but duplicates still get through. How should this be handled?",
		Tags:  []string{"webhooks", "architecture", "postgres"},
		Answers: []seedAnswer{
			{
				By:    "jcarter",
				Text:  "Checking first and then inserting is a race: two deliveries can both see that nothing exists. Let a unique constraint decide instead.\n\nStore each event's ID in a processed_events table with a unique index, and insert into it in the same transaction that creates the order. The second delivery hits the unique index, the transaction rolls back, and you return 200 so the provider stops retrying.",
				Votes: []string{"liamob", "dkim", "priyap", "anasouza"},
			},
			{
				By:    "meitanaka",
				Text:  "Also answer quickly. Verify the signature, store the event, return 200, and do the slow work in the background. Most duplicate deliveries happen because the handler took longer than the provider's timeout.",
				Votes: []string{"liamob", "jcarter"},
			},
		},
	},
}

func database(ctx context.Context) error {
	users := map[string]*models.User{}
	for _, person := range people {
		user, err := factories.User.Create(ctx, func(u *models.User) {
			u.Name = person.Name
			u.Nickname = person.Nickname
		})
		if err != nil {
			return err
		}
		users[person.Nickname] = &user
	}

	for _, seed := range questions {
		question := models.Question{UserID: users[seed.By].ID, Title: seed.Title, Text: seed.Text}
		if err := model.Create(ctx, &question); err != nil {
			return err
		}

		if err := actions.SyncTags(ctx, &question, seed.Tags); err != nil {
			return err
		}

		for _, reply := range seed.Answers {
			answer := models.Answer{QuestionID: question.ID, UserID: users[reply.By].ID, Text: reply.Text}
			if err := model.Create(ctx, &answer); err != nil {
				return err
			}

			for _, voter := range reply.Votes {
				if err := actions.CastVote(ctx, users[voter], &answer, 1); err != nil {
					return err
				}
			}
		}
	}

	return nil
}
