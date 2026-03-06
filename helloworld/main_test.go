package main

import "testing"

type HelloTestCase struct {
	testName string
	name     string
	language string
	want     string
}

func TestHello(t *testing.T) {
	tests := []HelloTestCase{
		{"saying hello to people", "Levy", "", "Hello, Levy!"},
		{"say 'Hello, World!' when an empty string is supplied", "", "", "Hello, World!"},
		{"in Portuguese", "Adilla", "pt-BR", "Olá, Adilla!"},
	}

	for _, test := range tests {
		t.Run(test.testName, func(t *testing.T) {
			got := Hello(test.name, test.language)
			want := test.want

			assertCorrectResult(t, got, want)
		})
	}

	// t.Run("saying hello to people", func(t *testing.T) {
	// 	got := Hello("Levy", "")
	// 	want := "Hello, Levy!"

	// 	assertCorrectResult(t, got, want)
	// })

	// t.Run("say 'Hello, World!' when an empty string is supplied", func(t *testing.T) {
	// 	got := Hello("", "")
	// 	want := "Hello, World!"

	// 	assertCorrectResult(t, got, want)
	// })

	// t.Run("in Portuguese", func(t *testing.T) {
	// 	got := Hello("Adilla", "pt-BR")
	// 	want := "Olá, Adilla!"

	// 	assertCorrectResult(t, got, want)

	// })
}

func assertCorrectResult(t testing.TB, got, want string) {
	t.Helper()

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
