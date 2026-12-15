package main

import "testing"

var (
	handmaidsTale	= Book{Author: "Margaret Atwood", Title: "The Handmaid's Tale"}
	oryxAndCrake	= Book{Author: "Margaret Atwood", Title: "Oryx and Crake"}
	theBellJar		= Book{Author: "Sylvia Plath", Title: "The Bell Jar"}
	janeEyre		= Book{Author: "Charlotte Brontë", Title: "Jane Eyre"}
)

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
			_ , err := loadBookworms(tc.bookwormsFile)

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

		})
	}
}	



