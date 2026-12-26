package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"surface/eval"
)

func parseAndCheck(s string) (eval.Expr, map[eval.Var]bool, error) {
	if s == "" {
		return nil, nil, fmt.Errorf("empty expression")
	}
	expr, err := eval.Parse(s)
	if err != nil {
		return nil, nil, err
	}
	vars := make(map[eval.Var]bool)
	if err := expr.Check(vars); err != nil {
		return nil, nil, err
	}
	return expr, vars, nil
}

func readVars(vars map[eval.Var]bool) eval.Env {
	env := make(eval.Env)
	reader := bufio.NewReader(os.Stdin)
	for v := range vars {
		for true {
			err := readVar(v, &env, reader)
			if err != nil {
				fmt.Printf("reading variable: %v\n", err)
				continue
			}
			break
		}
	}

	return env
}

func readVar(v eval.Var, env *eval.Env, reader *bufio.Reader) error {
	fmt.Printf("%s : ", v)
	line, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}

	fields := strings.Fields(line)
	if len(fields) != 1 {
		return fmt.Errorf("expected exactly 1 float, got %d", len(fields))
	}

	val, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return err
	}
	(*env)[v] = val
	return nil
}

func main() {
	fmt.Print("Enter expression: ")
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		fmt.Printf("%v", err)
		return
	}
	expr, vars, err := parseAndCheck(line)
	env := readVars(vars)
	result := expr.Eval(env)
	fmt.Println("Result:", result)
}
