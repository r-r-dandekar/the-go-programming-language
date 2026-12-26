package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"text/template"

	"surface/eval"
)

type CalcPageData struct {
	Expr      string
	Result    string
	Error     string
	HasResult bool
}

func parseAndCheck(s string) (eval.Expr, error) {
	if s == "" {
		return nil, fmt.Errorf("empty expression")
	}
	expr, err := eval.Parse(s)
	if err != nil {
		return nil, err
	}
	vars := make(map[eval.Var]bool)
	if err := expr.Check(vars); err != nil {
		return nil, err
	}
	for v := range vars {
		return nil, fmt.Errorf("undefined variable: %s", v)
	}
	return expr, nil
}

func calculatorPage(w http.ResponseWriter, r *http.Request) {
	expr, err := parseExprFromForm(r)
	if err != nil {
		data := CalcPageData{"", "", err.Error(), true}
		if err := calculatorTemplate.Execute(w, data); err != nil {
			log.Fatal(err)
		}
		return
	}
	env := make(eval.Env)
	result := expr.Eval(env)
	resultStr := strconv.FormatFloat(result, 'f', 2, 64)
	data := CalcPageData{expr.String(), resultStr, "", true}

	if err := calculatorTemplate.Execute(w, data); err != nil {
		log.Fatal(err)
	}
}

func parseExprFromForm(r *http.Request) (eval.Expr, error) {
	r.ParseForm()
	expr, err := parseAndCheck(r.Form.Get("expr"))
	if err != nil {
		return expr, fmt.Errorf("bad expr: %w", err)
	}
	log.Println("Expression:", expr)
	_, err = parseAndCheck(expr.String())
	if err != nil {
		return expr, fmt.Errorf("parsing error: %w", err)
	}
	log.Println("Expression parsed successfully")
	return expr, nil
}

var calculatorTemplate = template.Must(template.ParseFiles("templates/calculator.html"))

func main() {
	http.HandleFunc("/", calculatorPage)
	http.HandleFunc("/calculate", calculatorPage)
	log.Fatal(http.ListenAndServe(":8000", nil))
}
