# Build your own Git: reference code

Go reference code for the Build your own Git series. One folder per chapter, each with a test that runs the real `git` against what the code wrote.

    go test ./...

Needs Go and `git` on the path. The series text is in `src/content/build-your-own/git`.

The public companion repository github.com/farhad/byo-git is a copy of this folder: its files sit at the repository root and its workflow runs the same tests.
