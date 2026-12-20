package main

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestTrimClonePath(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"/charmbracelet/glow", "charmbracelet/glow"},
		{"/charmbracelet/glow/", "charmbracelet/glow"},
		{"/charmbracelet/glow.git", "charmbracelet/glow"},
		{"/charmbracelet/glow.git/", "charmbracelet/glow"},
		{"/charmbracelet/glow.GIT", "charmbracelet/glow"},
		{"/caarlos0/dotfiles.fish", "caarlos0/dotfiles.fish"},
		{"/group/sub/project.git/", "group/sub/project"},
	}
	for _, tc := range cases {
		if got := trimClonePath(tc.in); got != tc.want {
			t.Errorf("trimClonePath(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestGitHubSchemeCloneURL(t *testing.T) {
	u := githubReadmeURL("github://charmbracelet/glow.git/")
	if u == nil {
		t.Fatal("expected a GitHub URL")
	}
	if got, want := u.String(), "https://github.com/charmbracelet/glow"; got != want {
		t.Fatalf("github URL = %s, want %s", got, want)
	}

	u = githubReadmeURL("github://caarlos0/dotfiles.fish")
	if u == nil || u.String() != "https://github.com/caarlos0/dotfiles.fish" {
		t.Fatalf("dotfiles.fish URL = %v", u)
	}
}

func TestGitLabSchemeCloneURL(t *testing.T) {
	if u := gitlabReadmeURL("gitlab://group/sub/project.git/"); u != nil {
		t.Fatalf("subgroup gitlab:// URLs are not supported yet, got %s", u)
	}

	u := gitlabReadmeURL("gitlab://gitlab-org/gitlab.git/")
	if u == nil {
		t.Fatal("expected a GitLab URL")
	}
	if got, want := u.String(), "https://gitlab.com/gitlab-org/gitlab"; got != want {
		t.Fatalf("gitlab URL = %s, want %s", got, want)
	}
}

func TestFindGitHubREADMEAcceptsCloneURL(t *testing.T) {
	for _, raw := range []string{
		"https://github.com/charmbracelet/glow",
		"https://github.com/charmbracelet/glow/",
		"https://github.com/charmbracelet/glow.git",
		"https://github.com/charmbracelet/glow.git/",
	} {
		t.Run(raw, func(t *testing.T) {
			var apiPath string
			restore := stubReadmeClient(t, func(r *http.Request) (*http.Response, error) {
				switch r.URL.Host {
				case "api.github.com":
					apiPath = r.URL.Path
					return readmeResponse(http.StatusOK, `{"download_url":"https://cdn.test/README.md"}`), nil
				case "cdn.test":
					return readmeResponse(http.StatusOK, "# Glow\n"), nil
				default:
					t.Errorf("unexpected host %s", r.URL.Host)
					return readmeResponse(http.StatusNotFound, `{}`), nil
				}
			})
			defer restore()

			u, err := url.Parse(raw)
			if err != nil {
				t.Fatal(err)
			}
			src, err := findGitHubREADME(u)
			if err != nil {
				t.Fatal(err)
			}
			defer src.reader.Close() //nolint:errcheck
			if apiPath != "/repos/charmbracelet/glow/readme" {
				t.Fatalf("API path = %s", apiPath)
			}
			body, err := io.ReadAll(src.reader)
			if err != nil {
				t.Fatal(err)
			}
			if string(body) != "# Glow\n" {
				t.Fatalf("body = %q", body)
			}
		})
	}
}

func TestFindGitLabREADMEAcceptsCloneURL(t *testing.T) {
	for _, raw := range []string{
		"https://gitlab.com/group/sub/project",
		"https://gitlab.com/group/sub/project/",
		"https://gitlab.com/group/sub/project.git",
		"https://gitlab.com/group/sub/project.git/",
	} {
		t.Run(raw, func(t *testing.T) {
			var apiURL string
			restore := stubReadmeClient(t, func(r *http.Request) (*http.Response, error) {
				if strings.Contains(r.URL.Path, "/api/v4/projects/") || strings.Contains(r.URL.RawPath, "/api/v4/projects/") {
					apiURL = r.URL.String()
					return readmeResponse(http.StatusOK, `{"readme_url":"https://gitlab.com/group/sub/project/-/blob/main/README.md"}`), nil
				}
				if r.URL.String() != "https://gitlab.com/group/sub/project/-/raw/main/README.md" {
					t.Errorf("raw URL = %s", r.URL.String())
				}
				return readmeResponse(http.StatusOK, "# Project\n"), nil
			})
			defer restore()

			u, err := url.Parse(raw)
			if err != nil {
				t.Fatal(err)
			}
			src, err := findGitLabREADME(u)
			if err != nil {
				t.Fatal(err)
			}
			defer src.reader.Close() //nolint:errcheck
			if !strings.Contains(apiURL, "/projects/group%2Fsub%2Fproject") || strings.Contains(apiURL, ".git") {
				t.Fatalf("API URL = %s", apiURL)
			}
		})
	}
}

type readmeRoundTrip func(*http.Request) (*http.Response, error)

func (f readmeRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func stubReadmeClient(t *testing.T, rt readmeRoundTrip) func() {
	t.Helper()
	old := http.DefaultClient
	http.DefaultClient = &http.Client{Transport: rt}
	return func() { http.DefaultClient = old }
}

func readmeResponse(code int, body string) *http.Response {
	return &http.Response{
		StatusCode: code,
		Status:     http.StatusText(code),
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}
