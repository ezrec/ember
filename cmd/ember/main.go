//
// Copyright (C) 2026, Jason S. McMullan <jason.mcmullan@gmail.com>
// All rights reserved.
//
// Licensed under the MIT License:
//
// Permission is hereby granted, free of charge, to any person obtaining
// a copy of this software and associated documentation files (the "Software"),
// to deal in the Software without restriction, including without limitation
// the rights to use, copy, modify, merge, publish, distribute, sublicense,
// and/or sell copies of the Software, and to permit persons to whom the
// Software is furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included
// in all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING
// FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER
// DEALINGS IN THE SOFTWARE.
//
package main

import (
    "github.com/go-git/go-git/v6"
    "github.com/alecthomas/kong"
)

type State struct {
    Repository *git.Repository
}

func (st *State) Close() (err error) {
    if st.Repository != nil {
        err = st.Repository.Close()
        if err != nil {
            return
        }
        st.Repository = nil
    }

    return
}

type Cli struct {
	Repo string `cmd:"" help:"Repository to operate on"`
	Branch EmberBranch `cmd:"" help:"Show/create branches"`
	Cascade EmberCascade `cmd:"" help:"Cascading rebase from current branch"`
	Diff EmberDiff `cmd:"" help:"Diff between local and remote branches"`
	Issue EmberIssue `cmd:"" help:"Create new issue branch"`
	Lint EmberLint `cmd:"" help:"Lint the current tree"`
	Tidy EmberTidy `cmd:"" help:"Delete branches that are the same as their parents"`
	Update EmberUpdate `cmd:"" help:"Pull from master and rebase all branches"`
}

func (cl *Cli) AfterApply(st *State) (err error) {
    repo := cl.Repo
    if len(repo) == 0 {
        repo = "."
    }
    st.Repository, err = git.PlainOpen(repo)
    if err != nil {
        return
    }

    return
}

func main() {
    var cli Cli
    var state State
    ctx := kong.Parse(&cli, kong.Bind(&state))
    err := ctx.Run(&state)
    if err == nil {
        err = state.Close()
    }
    ctx.FatalIfErrorf(err)
}
