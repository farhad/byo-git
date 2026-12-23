# byo-git

Go reference code for [Build your own Git](https://boredgoose.ca/build-your-own/git/), a series on boredgoose.ca that rebuilds Git's storage one chapter at a time. Each chapter ends in a check where the real `git` reads what the code wrote.

| Folder | Chapter | Real-git check |
|---|---|---|
| `ch01` | Objects | `git cat-file -p` reads the blob |
| `ch02` | Trees | `git ls-tree` lists the directory; `git write-tree` gives the same name |
| `ch03` | Commits | `git log` shows the history; `git commit-tree` gives the same name |

Run every chapter's test:

    go test ./...

Needs Go and `git` on the path. The tests run the real `git` against objects the code wrote, so a wrong byte shows up as a failure.
