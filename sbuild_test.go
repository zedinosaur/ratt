package main

import (
	"os/exec"
	"slices"
	"strings"
	"testing"

	"pault.ag/go/debian/version"
)

func TestBuildCommandLine(t *testing.T) {
	v, err := version.Parse("1.2-1")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		builder sbuild
		want    []string
	}{
		{
			name:    "default",
			builder: sbuild{dist: "unstable"},
			want: []string{
				"sbuild", "--arch-all", "--dist=unstable", "--nolog", "foo_1.2-1",
			},
		},
		{
			name:    "keep build log",
			builder: sbuild{dist: "unstable", keepBuildLog: true},
			want: []string{
				"sbuild", "--arch-all", "--dist=unstable", "foo_1.2-1",
			},
		},
		{
			name:    "extra pockets",
			builder: sbuild{dist: "trixie", extraPockets: true, pocketsCodename: "trixie"},
			want: []string{
				"sbuild", "--arch-all", "--dist=trixie",
				"--extra-repository=deb-src http://deb.debian.org/debian trixie main",
				"--extra-repository=deb-src http://deb.debian.org/debian trixie-updates main",
				"--extra-repository=deb-src http://deb.debian.org/debian-security trixie-security main",
				"--nolog", "foo_1.2-1",
			},
		},
		{
			name: "extra experimental with extra debs",
			builder: sbuild{
				dist:              "unstable",
				extraExperimental: true,
				extraDebs:         []string{"/tmp/libbar1_2.0-1_amd64.deb"},
			},
			want: []string{
				"sbuild", "--arch-all", "--dist=unstable",
				"--extra-repository=deb-src http://deb.debian.org/debian unstable main",
				"--extra-repository=deb http://deb.debian.org/debian experimental main",
				"--extra-repository=deb-src http://deb.debian.org/debian experimental main",
				"--build-dep-resolver=aspcud",
				"--aspcud-criteria=-count(down),-count(changed,APT-Release:=/experimental/),-removed,-changed,-new",
				"--add-depends=libbar1 (= 2.0-1)",
				"--nolog", "foo_1.2-1",
				"--extra-package=/tmp/libbar1_2.0-1_amd64.deb",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.builder.buildCommandLine("foo", &v)
			if !slices.Equal(got, tt.want) {
				t.Errorf("buildCommandLine() =\n%q\nwant\n%q", got, tt.want)
			}
			for _, arg := range got {
				if strings.Contains(arg, "'") {
					t.Errorf("argument %q contains a quote, exec passes it to sbuild verbatim", arg)
				}
			}
		})
	}
}

func TestShellQuote(t *testing.T) {
	tests := []struct {
		arg  string
		want string
	}{
		{arg: "", want: "''"},
		{arg: "sbuild", want: "'sbuild'"},
		{arg: "--add-depends=foo (= 1.0)", want: "'--add-depends=foo (= 1.0)'"},
		{arg: "it's", want: `'it'\''s'`},
	}

	for _, tt := range tests {
		if got := shellQuote(tt.arg); got != tt.want {
			t.Errorf("shellQuote(%q) = %q, want %q", tt.arg, got, tt.want)
		}
	}
}

// TestShellJoinRoundTrip checks that a shell splits the dry-run command back
// into the exact arguments ratt would pass to exec.
func TestShellJoinRoundTrip(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh not found")
	}

	args := []string{
		"sbuild",
		"--extra-repository=deb-src http://deb.debian.org/debian trixie main",
		"--aspcud-criteria=-count(down),-count(changed,APT-Release:=/experimental/),-removed,-changed,-new",
		"--add-depends=libbar1 (= 2.0-1)",
		"it's",
		"$HOME `id` \\ \"",
		"",
	}

	out, err := exec.Command(sh, "-c", `printf '%s\0' `+shellJoin(args)).Output()
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
	if !slices.Equal(got, args) {
		t.Errorf("sh split the command into\n%q\nwant\n%q", got, args)
	}
}
