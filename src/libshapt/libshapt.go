// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026 C. Sayer

package libshapt

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func Runsh(shaptdb []string) []string {
	s := bufio.NewScanner(os.Stdin)
	fmt.Printf("\033[1;97m%s> \033[0m", shaptdb[0])
	if !s.Scan() {
		return nil
	}
	w := strings.Fields(s.Text())
	if len(w) == 0 {
		return Runsh(shaptdb)
	}
	kw1 := w[0]
	kw2 := ""
	if len(w) > 1 {
		kw2 = w[1]
	}
	//pack kw1 and 2 into one slice
	return []string{kw1, kw2}
}

// This will probably be deprecated soon in favor of one singular Runsh() function,
// but im too comfortable with this to do that
func Initialize(appname string) []string {
	shaptdb := []string{appname}
	return shaptdb
}
