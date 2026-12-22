package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/go-github/v68/github"
	"github.com/nutria-lang/nutriac"
)

//go:embed lookup.nutria
var script string

type fixture struct{ calls int }

func (f *fixture) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := req.Context().Err(); err != nil {
		return nil, err
	}
	f.calls++
	if req.Method != "GET" || req.URL.String() != "https://api.github.com/repos/demo-owner/demo-repo/issues/42" {
		return nil, errors.New("unexpected fixture request")
	}
	return &http.Response{
		StatusCode: 200,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Request:    req,
		Body:       io.NopCloser(strings.NewReader(`{"number":42,"title":"Review the onboarding flow"}`)),
	}, nil
}

func ticketAdapter(client *github.Client, allow int64) *nutria.EmbeddedTickets {
	return &nutria.EmbeddedTickets{
		AllowedNumber: allow,
		Lookup: func(ctx context.Context, n int64) (string, nutria.EmbeddedTicketStatus) {
			// Repository and client are host-owned. Only the validated ticket
			// number crosses the boundary; never surface raw SDK errors.
			if n != 42 || n != allow {
				return "", nutria.EmbeddedTicketUnavailable
			}
			issue, _, err := client.Issues.Get(ctx, "demo-owner", "demo-repo", int(n))
			var apiError *github.ErrorResponse
			if errors.As(err, &apiError) && apiError.Response != nil && apiError.Response.StatusCode == 404 {
				return "", nutria.EmbeddedTicketNotFound
			}
			if err != nil || issue == nil || issue.GetNumber() != int(n) || issue.IsPullRequest() {
				return "", nutria.EmbeddedTicketUnavailable
			}
			return issue.GetTitle(), nutria.EmbeddedTicketFound
		},
	}
}

func run(ctx context.Context, source string, out io.Writer, allow int64, f *fixture) error {
	client := github.NewClient(&http.Client{
		Transport:     f,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	})
	return nutria.Run(ctx, nutria.RunOptions{
		Source:  source,
		Stdout:  out,
		Tickets: ticketAdapter(client, allow),
	})
}

func main() {
	f := &fixture{}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := run(ctx, script, os.Stdout, 42, f); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("Mock SDK requests: %d\n", f.calls)
	f = &fixture{}
	err := run(ctx, script, os.Stdout, 0, f)
	fmt.Printf("Denied run: %v\nMock SDK requests after denial: %d\n", err, f.calls)
	if err == nil || f.calls != 0 {
		os.Exit(1)
	}
}
