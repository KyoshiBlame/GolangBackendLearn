package main

import (
	"bufio"
	"bytes"
	"strings"
	"testing"
)

var TestRes = `1
2
3
4
5
`

var TestOkRes = `1
2
3
4
5
`

func TestOk(t *testing.T) {
	in := bufio.NewReader(strings.NewReader(TestRes))
	out := new(bytes.Buffer)
	err := wweqqq(in, out)
	if err != nil {
		t.Errorf("test for ok failed")
	}
	res := out.String()
	if res != TestOkRes {
		t.Errorf("test for ok failed\n %v %v", res, TestOkRes)
	}
}
