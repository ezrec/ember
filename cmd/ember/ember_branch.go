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
package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/config"
	"github.com/go-git/go-git/v6/plumbing"
)

var color = map[string]string{
	"bold":    "\033[1m",
	"inverse": "\033[7m",
	"red":     "\033[31m",
	"green":   "\033[32m",
	"yellow":  "\033[33m",
	"blue":    "\033[34m",
	"purple":  "\033[35m",
	"teal":    "\033[36m",
	"normal":  "\033[m",
}

// GetAheadBehindCount mimics `git rev-list --left-right --count parent...child`
func GetAheadBehindCount(repo *git.Repository, parentHash, childHash *plumbing.Hash) (int, int, error) {
	// 1. Resolve parent branch to commit
	parentCommit, err := repo.CommitObject(*parentHash)
	if err != nil {
		return 0, 0, err
	}

	// 2. Resolve child branch to commit
	childCommit, err := repo.CommitObject(*childHash)
	if err != nil {
		return 0, 0, err
	}

	// 3. Find the merge base (common ancestor)
	bases, err := parentCommit.MergeBase(childCommit)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to find merge base: %w", err)
	}
	if len(bases) == 0 {
		return 0, 0, fmt.Errorf("no common merge base found")
	}
	// Use the primary merge base
	mergeBaseHash := bases[0].Hash

	// 4. Count left side (commits in parent but not child)
	leftCount, err := countCommitsToElement(repo, parentHash, mergeBaseHash)
	if err != nil {
		return 0, 0, err
	}

	// 5. Count right side (commits in child but not parent)
	rightCount, err := countCommitsToElement(repo, childHash, mergeBaseHash)
	if err != nil {
		return 0, 0, err
	}

	return leftCount, rightCount, nil
}

// Utility function to walk and count commits until reaching the target hash
func countCommitsToElement(repo *git.Repository, startHash *plumbing.Hash, stopHash plumbing.Hash) (int, error) {
	if *startHash == stopHash {
		return 0, nil
	}

	cIter, err := repo.Log(&git.LogOptions{From: *startHash})
	if err != nil {
		return 0, err
	}
	defer cIter.Close()

	count := 0
	for {
		commit, err := cIter.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return 0, err
		}

		// Stop counting once we reach the common merge base
		if commit.Hash == stopHash {
			break
		}
		count++
	}

	return count, nil
}

type EmberBranch struct {
}

func (eb *EmberBranch) Run(st *State) (err error) {
	bt := &BranchTree{
		Repository: st.Repository,
	}

	err = bt.Visit(nil, eb.Visitor)
	return
}

func (eb *EmberBranch) Visitor(repo *git.Repository, br *config.Branch) (out string, err error) {

	head_hash, err := repo.ResolveRevision("HEAD")
	if err != nil {
		return
	}
	branch_hash, err := repo.ResolveRevision(plumbing.Revision(br.Name))
	if err != nil {
		return
	}
	parent := br.Merge.String()
	parent_hash, err := repo.ResolveRevision(plumbing.Revision(parent))
	if err != nil {
		return
	}

	out_of_date := false
	remote_branch := false
	if strings.HasPrefix(br.Name, "refs/heads/") {
		remote := "origin/" + br.Name
		var remote_hash *plumbing.Hash
		remote_hash, err = repo.ResolveRevision(plumbing.Revision(remote))
		if err == nil {
			out_of_date = !branch_hash.Equal(*remote_hash)
			remote_branch = true
		}
	}

	is_here := branch_hash.Equal(*head_hash)
	tidy := branch_hash.Equal(*parent_hash)

	// Mark branches that can be tidied with a red '=' sign
	colors := " "
	if tidy {
		colors += color["red"] + color["inverse"] + "=" + color["normal"]
	}

	// Make the branch we are currently on bold
	if is_here {
		colors += color["bold"]
	}

	commit_color := ""
	if out_of_date {
		// If the branch does not match the GitHub branch
		commit_color += color["yellow"]
	} else if !remote_branch {
		// If the branch is not on GitHub
		commit_color += color["inverse"]
	}

	// Collect the number of 'diffs added' vs 'diffs removed' to @{upstream}
	down, up, err := GetAheadBehindCount(repo, parent_hash, branch_hash)
	if err != nil {
		return
	}

	// If added diffs, color green
	up_down := ""
	if up > 0 {
		up_down += color["green"] + fmt.Sprintf("%v", up) + color["normal"]
	} else {
		up_down += fmt.Sprintf("%v", up)
	}

	up_down += ":"

	// If removed diffs, color red
	if down > 0 {
		up_down += color["red"] + fmt.Sprintf("%v", down) + color["normal"]
	} else {
		up_down += fmt.Sprintf("%v", down)
	}

	branch_commit, err := repo.CommitObject(*branch_hash)
	if err != nil {
		return
	}

	short := branch_hash.String()[:8]
	title, _, _ := strings.Cut(branch_commit.Message, "\n")

	out = colors + br.Name + color["normal"] + " "
	out += up_down + " "
	out += commit_color + short + color["normal"] + " "
	out += title

	return
}
