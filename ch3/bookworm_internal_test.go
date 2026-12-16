package main

import (
	"reflect"
	"testing"
)

var (
	handmaidsTale	= Book{Author: "Margaret Atwood", Title: "The Handmaid's Tale"}
	oryxAndCrake	= Book{Author: "Margaret Atwood", Title: "Oryx and Crake"}
	theBellJar		= Book{Author: "Sylvia Plath", Title: "The Bell Jar"}
	janeEyre		= Book{Author: "Charlotte Brontë", Title: "Jane Eyre"}
)

func equalBooks(t *testing.T, books, target []Book) bool {
	t.Helper()

	if len(books) != len(target){
		return false
	}

	for i := range books {
		if books[i] != target[i] {
			return false
		}
	}
	return true
}

func equalBookworms(t *testing.T, bookworms, target []Bookworm) bool {
	t.Helper()

	if len(bookworms) != len(target) {
		return false
	}
	
	for i := range bookworms{
		if bookworms[i].Name != target[i].Name {
			return false
		}
		if !equalBooks(t, bookworms[i].Books, target[i].Books) {
			return false
		}

	}
	return true
}

func equalBooksCount(t *testing.T, got, want  map[Book]uint) bool {
	t.Helper()

	if len(got) != len(want){
		return false
	}

	for book, targetCount := range want{
		count, ok := got[book]
		if !ok || targetCount != count {
			return false
		}
	}
	return true
}

func TestBookCount(t *testing.T){
	type testCase struct {
		input []Bookworm
		want	map[Book]uint
	}	

	tests := map[string]testCase{
		"file exists": {
			input: []Bookworm {
				{Name: "Fadi", Books: []Book{handmaidsTale, theBellJar}},
				{Name: "Peggy", Books: []Book{oryxAndCrake, handmaidsTale, janeEyre}},
			},
			want: map[Book]uint{
				janeEyre:1,
				oryxAndCrake:1,
				handmaidsTale:2,
				theBellJar:1,
			},
		},

	}
	for name, tc := range tests{
		t.Run(name, func(t *testing.T){
			got := booksCount(tc.input)

			if !equalBooks(t, got, tc.want){
				t.Errorf("expected %q, got %q", tc.want, got)
			}
		})
	}
}	





func TestBookworm(t *testing.T){

	type testCase struct {
		bookwormsFile	string
		want			[]Bookworm
		wantErr		bool
	}	

	tests := map[string]testCase{
		"file exists": {
			bookwormsFile: "testdata/bookworms.json",
			want: []Bookworm {
				{Name: "Fadi", Books: []Book{handmaidsTale, theBellJar}},
				{Name: "Peggy", Books: []Book{oryxAndCrake, handmaidsTale, janeEyre}},
			},
			wantErr: false,
		},
		"file doesn't exists": {
			bookwormsFile: "testdata/nothing_here.json",
			want: nil,
			wantErr: true,
		},
		"invalid JSON": {
			bookwormsFile: "testdata/invalid.json",
			want: nil,
			wantErr: true,
		},
	}
	for name, tc := range tests{
		t.Run(name, func(t *testing.T){
			got , err := loadBookworms(tc.bookwormsFile)

			if tc.wantErr{
				if err == nil {
					t.Errorf("expected error, got nothing")
				}
			}

			if !tc.wantErr{
				if err != nil{
					t.Errorf("expected no error, got error")
				}
			}

			if !equalBookworms(t, got, tc.want){
				t.Errorf("expected %q, got %q", tc.want, got )
			}

			// is the same but slow but works 
			if !reflect.DeepEqual(got, tc.want){
				t.Errorf("expected %q, got %q", tc.want, got )
			}

		})
	}
}	



