# Notes

## Stylistic Notes
 - "Because error messages are frequently chained together, message strings should not be capital-
ized and newlines should be avoided. The resulting errors may be long, but they will be self-
contained when found by tools like `grep`."

## Pitfalls

### shadowing of variables by :=
This sort of problem:
```
cfg := "default-config"

if true {
    // cfg already exists in outer scope, so := is valid because err is new.
    // Because we are inside a new block scope, cfg is a NEW inner variable, shadowing the outer cfg.
    cfg, err := readConfig()
    fmt.Println("inside block:", cfg, err) // prod-config, missing key
}

// Outer cfg still holds "default-config".
fmt.Println("outside block:", cfg) // default-config
```


## Topics to Re-Read
 - Type Assersions (7.10)


## Linux Commands

### grep
```
grep -rn "search term" .
grep -rn "search term" ..
grep -rn --include="*.go" "search term" ../..
```