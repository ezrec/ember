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

    "github.com/go-git/go-git/v6"
    "github.com/go-git/go-git/v6/config"
    "github.com/go-git/go-git/v6/plumbing"
)

type BranchTree struct {
	Repository *git.Repository
	btree map[string]([](*config.Branch))
}

func (bt *BranchTree) visit(branch *config.Branch,
						    visitor func (br *config.Branch) string, depth int) (err error) {
	if branch == nil {
		// Get active branch
		var ref *plumbing.Reference
		ref, err = bt.Repository.Head()
		if err != nil {
			err = fmt.Errorf("HEAD %v", err)
			return
		}
		branch_name := ref.Name().Short()
		if err != nil {
			return
		}
		branch, err = bt.Repository.Branch(branch_name)
		if err != nil {
			return
		}
	}

	if bt.btree == nil {
		bt.btree = make(map[string]([](*config.Branch)))
		iter, iter_err := bt.Repository.Branches()
		if iter_err != nil {
			err = iter_err
			return
		}
		iter.ForEach(func (ref *plumbing.Reference) error {
			path := ref.Name().Short()
			br, br_err := bt.Repository.Branch(path)
			if br_err != nil {
				return br_err
			}
			upstream := br.Remote
			bt.btree[upstream] = append(bt.btree[upstream], br)
			return nil
		})
		iter.Close()
	}

	// Operate on this branch
	fmt.Printf("%v\n", visitor(branch))

	// For each subtree..
	children, _ := bt.btree[branch.Name]
	for  n, child := range children {
		style := fmt.Sprintf("%*s", 1 + depth * 4, " ")

		last := n == (len(children) - 1)

		if !last {
			style += "  ├─"
		} else {
			style += "  └─"
		}

		fmt.Printf("%v", style)

		bt.visit(child, visitor, depth + 1)
	}

	return
}

func (bt *BranchTree) Visit(branch *config.Branch, visitor func (br *config.Branch) string) (err error) {
	err = bt.visit(branch, visitor, 0)
	return
}
