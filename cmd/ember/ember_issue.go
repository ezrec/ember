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
	"fmt"
	"os"
	"strings"

	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/config"
	"github.com/go-git/go-git/v6/plumbing"
)

type EmberIssue struct {
	Issue int `arg:"" help:"issue number"`
	Extra []string `arg:"" help:"extra description"`
}

func (ei *EmberIssue) Run(st *State) (err error) {
	branch_name := fmt.Sprintf("%v/%v-%v", os.Getenv("USER"), ei.Issue, strings.Join(ei.Extra, "-"))

	active_branch, err := st.Repository.Head()
	if err != nil {
		return
	}
	if active_branch.Name() == "" {
		err = fmt.Errorf("not on an active branch")
		return
	}

	branch_config := &config.Branch{
		Name: branch_name,
		Remote: ".",
		Merge: active_branch.Name(),
	}

	err = st.Repository.CreateBranch(branch_config)
	if err != nil {
		return
	}

	wt, err := st.Repository.Worktree()
	if err != nil {
		return
	}

	branch := plumbing.NewBranchReferenceName(branch_name)

	co := &git.CheckoutOptions{
		Branch: branch,
		Create: true,
	}

	err = wt.Checkout(co)
	if err != nil {
		return
	}

	return
}


