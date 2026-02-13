package git

import (
    "time"
    "github.com/go-git/go-git/v5"
    "github.com/go-git/go-git/v5/plumbing/object"
)

func InitAndCommit(path, commitMsg string) error {
    r, err := git.PlainInit(path, false)
    if err != nil {
        return err
    }

    wt, err := r.Worktree()
    if err != nil {
        return err
    }

    if _, err := wt.Add("."); err != nil {
        return err
    }

    _, err = wt.Commit(commitMsg, &git.CommitOptions{
        Author: &object.Signature{
            Name:  "EPSE",
            Email: "epse@localhost",
            When:  time.Now(),
        },
    })
    return err
}
