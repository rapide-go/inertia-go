package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	inertia "github.com/rapide-go/inertia-go-go"
)

type User struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func main() {
	cfg := inertia.NewConfig(
		inertia.WithVersion("1"),
		inertia.WithSSR(inertia.NewHttpGateway().WithHotFile("public/hot")),
		inertia.WithShare(func(req *inertia.Request) inertia.Props {
			return inertia.Props{
				"appName": "Inertia-Go",
				"plans": inertia.Once(func(ctx context.Context) ([]string, error) {
					return []string{"free", "pro", "enterprise"}, nil
				}).Until(time.Hour),
			}
		}),
		inertia.WithRootView(func(v *inertia.View) string {
			return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
  <meta charset="utf-8" />
  <script type="module" src="/build/app.js"></script>
  %s
</head>
<body>%s</body>
</html>`, strings.Join(v.Head, "\n"), v.Body)
		}),
	)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		user := User{ID: 1, Name: "Ada Lovelace", Email: "ada@example.com"}
		_ = inertia.From(r).Render("Users/Show", inertia.Props{
			"user": user,
			"activity": inertia.Defer(func(ctx context.Context) ([]string, error) {
				return []string{"Signed in", "Updated profile"}, nil
			}).Group("sidebar").Rescue(),
			"billing": inertia.Optional(func(ctx context.Context) (string, error) {
				return "Pro Plan ($29/mo)", nil
			}),
		}).WithViewData("title", user.Name).Send(w)
	})

	handler := inertia.Middleware(cfg)(mux)
	log.Println("inertia-go listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
