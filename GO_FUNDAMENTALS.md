# Go Language Fundamentals - Complete Reference Guide

A comprehensive reference for Go programming fundamentals with syntax, examples, and best practices.

---

## Table of Contents

1. [Variables & Constants](#variables--constants)
2. [Data Types](#data-types)
3. [Operators](#operators)
4. [Control Flow](#control-flow)
5. [Functions](#functions)
6. [Arrays & Slices](#arrays--slices)
7. [Maps](#maps)
8. [Structs](#structs)
9. [Interfaces](#interfaces)
10. [Error Handling](#error-handling)
11. [Defer, Panic & Recover](#defer-panic--recover)

---

## Variables & Constants

### Variable Declaration

```go
// Explicit type declaration
var name string = "Alice"
var age int = 25
var salary float64 = 50000.50
var isActive bool = true

// Short declaration (inside functions only)
city := "New York"
count := 10

// Multiple variables
var (
    x int = 100
    y string = "test"
    z bool = false
)

// Multiple in one line
var a, b, c int = 1, 2, 3

// Blank identifier (discard value)
_, err := someFunction()
```

| Syntax | Scope | Notes |
|--------|-------|-------|
| `var x type = value` | Package/Function | Explicit declaration |
| `x := value` | Function only | Short declaration, type inferred |
| `var x type` | Package/Function | Zero value assigned |
| `var (...)` | Package/Function | Multiple declarations |

### Zero Values (Default Values)

```go
var i int          // 0
var f float64      // 0.0
var s string       // "" (empty string)
var b bool         // false
var p *int         // nil (pointer)
var sl []int       // nil (slice)
var m map[string]int // nil (map)
```

### Constants

```go
// Single constant
const PI = 3.14159
const MaxInt int = 1000

// Multiple constants
const (
    Sunday = 0
    Monday = 1
    Tuesday = 2
)

// Constants are computed at compile time
const (
    KB = 1024
    MB = KB * 1024
    GB = MB * 1024
)

// Untyped constants
const x = 10          // Can be int, float, etc.
const s = "hello"     // Can be string or rune
```

**Key Points:**
- Constants must be assigned at compile time
- Cannot be reassigned
- No `:=` operator for constants
- Constants can be untyped

---

## Data Types

### Primitive Types

```go
// Integers
int, int8, int16, int32, int64      // Signed
uint, uint8, uint16, uint32, uint64 // Unsigned
byte                                 // Alias for uint8
rune                                 // Alias for int32 (Unicode point)

// Floats
float32, float64

// Complex
complex64, complex128

// Boolean
bool

// String
string
```

### Type Conversion

```go
// Implicit conversion (not allowed in Go)
var x int = 10
var y float64 = x  // ERROR: cannot use int as float64

// Explicit conversion
var x int = 10
var y float64 = float64(x)  // OK: 10.0

// String conversion
str := "42"
num, err := strconv.Atoi(str)           // String to int
num, err := strconv.ParseInt(str, 10, 64) // String to int64
floatVal, err := strconv.ParseFloat(str, 64) // String to float64

intNum := 100
strNum := strconv.Itoa(intNum)          // Int to string

// Type assertion (for interfaces)
var i interface{} = 42
val, ok := i.(int)  // val = 42, ok = true
```

### Type Aliases

```go
type Age int
type Email string

var myAge Age = 25
var myEmail Email = "test@example.com"
```

### Pointers

```go
// Pointer declaration
var ptr *int
var ptr *string

// Address-of operator (&)
x := 10
ptr := &x  // ptr points to x

// Dereference operator (*)
fmt.Println(*ptr)  // prints 10

// Modify through pointer
*ptr = 20
fmt.Println(x)     // prints 20

// Pointer to struct
type Person struct {
    Name string
    Age  int
}

p := Person{"Alice", 30}
ptr := &p
ptr.Name = "Bob"  // Can access fields without dereferencing
```

### String Operations

```go
// String concatenation
str := "Hello" + " " + "World"

// String indexing
str := "Hello"
ch := str[0]  // 'H' (byte)

// String slicing
str := "Hello"
sub := str[1:4]  // "ell"

// String length
len(str)  // 5

// Loop through string
for i, ch := range "Hello" {
    fmt.Printf("Index: %d, Char: %c\n", i, ch)  // ch is rune
}
```

---

## Operators

### Arithmetic Operators

```go
a := 10
b := 3

a + b   // 13 (addition)
a - b   // 7 (subtraction)
a * b   // 30 (multiplication)
a / b   // 3 (division)
a % b   // 1 (modulo)

// Increment and decrement
a++  // 11
b--  // 2
```

### Comparison Operators

```go
5 == 5    // true
5 != 3    // true
5 > 3     // true
5 >= 5    // true
3 < 5     // true
3 <= 5    // true

// Comparing strings
"abc" == "abc"   // true
"abc" < "def"    // true (lexicographic)
```

### Logical Operators

```go
true && true   // true (AND)
true || false  // true (OR)
!true          // false (NOT)

// Short-circuit evaluation
if x != 0 && 10/x > 5 {  // Won't panic if x == 0
    // ...
}
```

### Bitwise Operators

```go
a := 5      // 0101
b := 3      // 0011

a & b   // 0001 (AND)
a | b   // 0111 (OR)
a ^ b   // 0110 (XOR)
a &^ b  // 0100 (AND NOT)
a << 1  // 1010 (left shift)
a >> 1  // 0010 (right shift)
^a      // 1010 (NOT)
```

### Assignment Operators

```go
x := 10

x += 5   // x = x + 5
x -= 3   // x = x - 3
x *= 2   // x = x * 2
x /= 4   // x = x / 4
x %= 3   // x = x % 3

x &= 2   // x = x & 2
x |= 4   // x = x | 4
x ^= 1   // x = x ^ 1
x <<= 2  // x = x << 2
x >>= 1  // x = x >> 1
```

---

## Control Flow

### If/Else Statements

```go
// Simple if
if x > 5 {
    fmt.Println("x is greater than 5")
}

// if-else
if age >= 18 {
    fmt.Println("Adult")
} else {
    fmt.Println("Minor")
}

// if-else if-else
if score >= 90 {
    fmt.Println("Grade: A")
} else if score >= 80 {
    fmt.Println("Grade: B")
} else if score >= 70 {
    fmt.Println("Grade: C")
} else {
    fmt.Println("Grade: F")
}

// if with short statement
if num := 100; num%2 == 0 {
    fmt.Println("100 is even")
}
// num is only available inside if block
```

### For Loops

```go
// Traditional for loop
for i := 0; i < 5; i++ {
    fmt.Println(i)
}

// While-like loop (no init or increment)
count := 0
for count < 3 {
    fmt.Println(count)
    count++
}

// Infinite loop
for {
    if condition {
        break
    }
    // ...
}

// Range loop (slices)
numbers := []int{1, 2, 3, 4, 5}
for index, value := range numbers {
    fmt.Printf("Index: %d, Value: %d\n", index, value)
}

// Range loop (only values)
for _, value := range numbers {
    fmt.Println(value)
}

// Range loop (only indices)
for i := range numbers {
    fmt.Println(i)
}

// Range loop (maps)
person := map[string]string{
    "name": "Alice",
    "city": "NY",
}
for key, value := range person {
    fmt.Printf("%s: %s\n", key, value)
}

// Range loop (strings)
for i, ch := range "Hello" {
    fmt.Printf("%d: %c\n", i, ch)  // ch is rune
}

// Break and continue
for i := 0; i < 10; i++ {
    if i == 3 {
        continue  // Skip to next iteration
    }
    if i == 7 {
        break     // Exit loop
    }
    fmt.Print(i, " ")
}
```

### Switch Statements

```go
// Basic switch
day := 3
switch day {
case 1:
    fmt.Println("Monday")
case 2:
    fmt.Println("Tuesday")
case 3:
    fmt.Println("Wednesday")
default:
    fmt.Println("Other day")
}

// Switch without condition (like if-else)
score := 85
switch {
case score >= 90:
    fmt.Println("Grade: A")
case score >= 80:
    fmt.Println("Grade: B")
default:
    fmt.Println("Grade: C")
}

// Multiple cases
ch := 'a'
switch ch {
case 'a', 'e', 'i', 'o', 'u':
    fmt.Println("Vowel")
default:
    fmt.Println("Consonant")
}

// Fallthrough (rare)
x := 2
switch x {
case 1:
    fmt.Println("One")
    fallthrough
case 2:
    fmt.Println("One or Two")
    fallthrough
case 3:
    fmt.Println("One, Two, or Three")
}
```

---

## Functions

### Function Declaration

```go
// Basic function
func greet(name string) string {
    return "Hello, " + name
}

// Multiple parameters
func add(a int, b int) int {
    return a + b
}

// Shortened parameter types (same type)
func add(a, b int) int {
    return a + b
}

// Multiple return values
func divide(a, b int) (int, error) {
    if b == 0 {
        return 0, fmt.Errorf("cannot divide by zero")
    }
    return a / b, nil
}

// Named return values
func getCoordinates() (x, y int) {
    x = 10
    y = 20
    return  // Returns x and y
}

// Variadic function (variable number of arguments)
func sum(numbers ...int) int {
    total := 0
    for _, num := range numbers {
        total += num
    }
    return total
}

sum(1, 2, 3, 4, 5)  // Pass multiple arguments
```

### Function Calls & Arguments

```go
// By value (copy)
func increment(x int) {
    x++
}
num := 5
increment(num)
fmt.Println(num)  // 5 (unchanged)

// By reference (pointer)
func increment(x *int) {
    *x++
}
num := 5
increment(&num)
fmt.Println(num)  // 6 (changed)

// Passing slices (reference type)
func append2(slice []int, val int) {
    slice = append(slice, val)
}
s := []int{1, 2}
append2(s, 3)
fmt.Println(s)  // [1 2] (slice header not modified)

// Better: return modified slice
func append2(slice []int, val int) []int {
    return append(slice, val)
}
s = append2(s, 3)
fmt.Println(s)  // [1 2 3]
```

### Anonymous Functions & Closures

```go
// Anonymous function
func() {
    fmt.Println("Anonymous function")
}()

// Anonymous function with parameters
func(name string) {
    fmt.Println("Hello, " + name)
}("Alice")

// Closure - function accessing outer variables
func() {
    x := 10
    f := func() int {
        return x * 2
    }
    fmt.Println(f())  // 20
}()

// Counter using closure
func makeCounter() func() int {
    count := 0
    return func() int {
        count++
        return count
    }
}

counter := makeCounter()
fmt.Println(counter())  // 1
fmt.Println(counter())  // 2
fmt.Println(counter())  // 3
```

### First-Class Functions

```go
// Function as variable
var multiply func(int, int) int
multiply = func(a, b int) int {
    return a * b
}
fmt.Println(multiply(3, 4))  // 12

// Function as parameter
func applyOperation(a, b int, op func(int, int) int) int {
    return op(a, b)
}
result := applyOperation(5, 3, func(a, b int) int {
    return a + b
})
fmt.Println(result)  // 8

// Function as return value
func getOperation(op string) func(int, int) int {
    switch op {
    case "add":
        return func(a, b int) int { return a + b }
    case "multiply":
        return func(a, b int) int { return a * b }
    default:
        return func(a, b int) int { return 0 }
    }
}

add := getOperation("add")
fmt.Println(add(5, 3))  // 8
```

### Defer Statement

```go
// Defer executes at end of function (LIFO order)
func example() {
    defer fmt.Println("Third")
    defer fmt.Println("Second")
    fmt.Println("First")
}

// Output:
// First
// Second
// Third

// Common use: cleanup/resource management
func readFile(filename string) (string, error) {
    file, err := os.Open(filename)
    if err != nil {
        return "", err
    }
    defer file.Close()  // Always closes file

    // Read file...
    return content, nil
}

// Defer with arguments (evaluated immediately)
x := 10
defer fmt.Println(x)  // Prints 10, not current value
x = 20
```

---

## Arrays & Slices

### Arrays

```go
// Array declaration
var arr [5]int
arr[0] = 10
arr[1] = 20

// Array with initialization
numbers := [5]int{1, 2, 3, 4, 5}

// Array with implicit length
arr := [...]int{1, 2, 3, 4, 5}  // Length inferred as 5

// Array properties
len(arr)     // Length
cap(arr)     // Capacity (same as length for arrays)

// Iterating arrays
for i, val := range arr {
    fmt.Printf("Index: %d, Value: %d\n", i, val)
}

// Multi-dimensional arrays
matrix := [3][3]int{
    {1, 2, 3},
    {4, 5, 6},
    {7, 8, 9},
}
```

### Slices

```go
// Slice declaration
var slice []int
slice = make([]int, 5)          // Length 5
slice = make([]int, 3, 10)      // Length 3, capacity 10

// Slice with initialization
slice := []int{1, 2, 3, 4, 5}

// Slice from array
arr := [5]int{1, 2, 3, 4, 5}
slice := arr[1:4]  // [2, 3, 4]

// Slice operations
numbers := []int{1, 2, 3, 4, 5}
numbers[:3]    // [1, 2, 3] (from start to index 3)
numbers[2:]    // [3, 4, 5] (from index 2 to end)
numbers[1:4]   // [2, 3, 4] (from index 1 to 4)

// Slice properties
len(slice)     // Length
cap(slice)     // Capacity
slice = append(slice, 6)  // Append element

// Append multiple
slice = append(slice, 7, 8, 9)

// Append slice to slice
s1 := []int{1, 2, 3}
s2 := []int{4, 5, 6}
s1 = append(s1, s2...)  // [1, 2, 3, 4, 5, 6]

// Copy slice
src := []int{1, 2, 3}
dst := make([]int, len(src))
copy(dst, src)

// Remove element (create new slice)
i := 2  // index to remove
slice = append(slice[:i], slice[i+1:]...)
```

### Slice Internals

```go
// Slice header: pointer, length, capacity
// When you pass slice to function, header is copied
func modifySlice(s []int) {
    s = append(s, 100)  // Doesn't affect original slice
}

s := []int{1, 2, 3}
modifySlice(s)
fmt.Println(s)  // [1, 2, 3] (unchanged)

// To modify: return new slice or use pointer
func modifySlice(s []int) []int {
    return append(s, 100)
}
s = modifySlice(s)
fmt.Println(s)  // [1, 2, 3, 100]
```

---

## Maps

### Map Declaration & Initialization

```go
// Empty map
var m map[string]int

// Map with make
m := make(map[string]int)

// Map with initialization
m := map[string]string{
    "name": "Alice",
    "city": "New York",
}

// Map with non-string keys
m := map[int]string{
    1: "One",
    2: "Two",
}
```

### Map Operations

```go
// Add/update
m["key"] = "value"

// Get value
val := m["key"]

// Check if key exists
val, exists := m["key"]
if exists {
    fmt.Println(val)
}

// If key doesn't exist, zero value is returned
val := m["nonexistent"]  // "" for string maps

// Delete
delete(m, "key")

// Length
len(m)

// Iterate
for key, value := range m {
    fmt.Printf("%s: %v\n", key, value)
}

// Only keys
for key := range m {
    fmt.Println(key)
}

// Only values
for _, value := range m {
    fmt.Println(value)
}
```

### Map Characteristics

```go
// Keys must be comparable
m := map[string]int{}    // OK
m := map[int]string{}    // OK
m := map[[]int]string{}  // ERROR: slices not comparable

// Maps are reference types
m1 := map[string]int{"a": 1}
m2 := m1
m2["a"] = 2
fmt.Println(m1["a"])  // 2 (both reference same map)

// Not thread-safe for concurrent writes
// Use sync.Mutex for concurrent access

// Nested maps
m := map[string]map[string]int{
    "john": {"math": 90, "english": 85},
    "jane": {"math": 95, "english": 92},
}
fmt.Println(m["john"]["math"])  // 90
```

---

## Structs

### Struct Definition

```go
// Basic struct
type Person struct {
    Name string
    Age  int
    City string
}

// Create struct
p := Person{"Alice", 30, "New York"}

// Named fields
p := Person{
    Name: "Alice",
    Age:  30,
    City: "New York",
}

// Partial initialization
p := Person{Name: "Alice"}  // Age: 0, City: ""

// Anonymous struct
var book = struct {
    Title  string
    Author string
    Pages  int
}{
    Title:  "Go Programming",
    Author: "John Doe",
    Pages:  350,
}

// Access fields
fmt.Println(p.Name)
p.Age = 31

// Pointer to struct
ptr := &p
fmt.Println(ptr.Name)  // Can access without dereferencing
ptr.Age = 32
```

### Embedded Structs (Composition)

```go
// Embedded struct
type Address struct {
    Street string
    City   string
    Zip    string
}

type Person struct {
    Name    string
    Address  // Embedded
}

// Usage
p := Person{
    Name: "Alice",
    Address: Address{
        Street: "123 Main St",
        City:   "New York",
        Zip:    "10001",
    },
}

fmt.Println(p.Name)         // Alice
fmt.Println(p.City)         // New York (promoted field)
fmt.Println(p.Address.City) // New York
```

### Methods on Structs

```go
type Rectangle struct {
    Width  float64
    Height float64
}

// Method with value receiver (copy)
func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

// Method with pointer receiver (can modify)
func (r *Rectangle) Scale(factor float64) {
    r.Width *= factor
    r.Height *= factor
}

// Usage
rect := Rectangle{Width: 10, Height: 5}
fmt.Println(rect.Area())  // 50

rect.Scale(2)  // Modifies rect
fmt.Println(rect.Area())  // 200
```

---

## Interfaces

### Interface Definition & Implementation

```go
// Define interface
type Shape interface {
    Area() float64
    Perimeter() float64
}

// Implement interface
type Circle struct {
    Radius float64
}

func (c Circle) Area() float64 {
    return 3.14159 * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
    return 2 * 3.14159 * c.Radius
}

// Use interface
func PrintShape(s Shape) {
    fmt.Printf("Area: %.2f, Perimeter: %.2f\n", s.Area(), s.Perimeter())
}

circle := Circle{Radius: 5}
PrintShape(circle)  // Works because Circle implements Shape
```

### Empty Interface

```go
// Empty interface can hold any type
func PrintAnything(data interface{}) {
    fmt.Println(data)
}

PrintAnything(42)
PrintAnything("hello")
PrintAnything([]int{1, 2, 3})

// Type assertion
var i interface{} = 42
val, ok := i.(int)      // val = 42, ok = true

// Type switch
switch v := i.(type) {
case int:
    fmt.Printf("%d is an int\n", v)
case string:
    fmt.Printf("%s is a string\n", v)
default:
    fmt.Printf("Unknown type: %T\n", i)
}
```

---

## Error Handling

### Error Interface

```go
// Error is an interface
type error interface {
    Error() string
}

// Return error
func divide(a, b int) (int, error) {
    if b == 0 {
        return 0, fmt.Errorf("cannot divide by zero")
    }
    return a / b, nil
}

// Check error
result, err := divide(10, 2)
if err != nil {
    fmt.Println("Error:", err)
}

// Custom error
type ValidationError struct {
    Field   string
    Message string
}

func (e ValidationError) Error() string {
    return fmt.Sprintf("Field '%s': %s", e.Field, e.Message)
}

err := ValidationError{Field: "age", Message: "must be positive"}
fmt.Println(err)  // Field 'age': must be positive
```

### Error Patterns

```go
// Pattern 1: Check error immediately
if err := doSomething(); err != nil {
    // Handle error
}

// Pattern 2: Named returns with error
func process() (result string, err error) {
    // ...
    return "data", nil
}

// Pattern 3: Type assertion for specific errors
if err != nil {
    if valErr, ok := err.(ValidationError); ok {
        fmt.Println("Validation error:", valErr.Message)
    }
}
```

---

## Defer, Panic & Recover

### Defer

```go
// Defer executes at end of function
func example() {
    defer fmt.Println("3")
    defer fmt.Println("2")
    fmt.Println("1")
}

// Output: 1 2 3

// Resource cleanup
func readFile(filename string) (string, error) {
    file, err := os.Open(filename)
    if err != nil {
        return "", err
    }
    defer file.Close()
    
    // Read and return
    data, _ := ioutil.ReadAll(file)
    return string(data), nil
}
```

### Panic & Recover

```go
// Panic stops execution
func divide(a, b int) int {
    if b == 0 {
        panic("Division by zero")
    }
    return a / b
}

// Recover catches panic
func safeDivide(a, b int) int {
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("Recovered from:", r)
        }
    }()
    return divide(a, b)
}

// Usage
result := safeDivide(10, 0)  // Prints: Recovered from: Division by zero
```

---

## Quick Reference Tables

### Common String Functions

| Function | Purpose | Example |
|----------|---------|---------|
| `len(s)` | Length | `len("hello")` → 5 |
| `s[i]` | Character at index | `"hello"[0]` → 'h' |
| `s[i:j]` | Substring | `"hello"[1:4]` → "ell" |
| `strings.Contains(s, substr)` | Check substring | `Contains("hello", "ll")` → true |
| `strings.HasPrefix(s, prefix)` | Check prefix | `HasPrefix("hello", "he")` → true |
| `strings.ToUpper(s)` | Uppercase | `ToUpper("hello")` → "HELLO" |
| `strings.ToLower(s)` | Lowercase | `ToLower("HELLO")` → "hello" |
| `strings.TrimSpace(s)` | Remove whitespace | `TrimSpace("  hello  ")` → "hello" |
| `strings.Split(s, sep)` | Split string | `Split("a,b,c", ",")` → ["a", "b", "c"] |
| `strings.Join([]string, sep)` | Join strings | `Join(["a", "b"], ",")` → "a,b" |

### Common Slice Functions

| Function | Purpose | Example |
|----------|---------|---------|
| `make([]T, len, cap)` | Create slice | `make([]int, 5)` |
| `len(s)` | Length | `len([]int{1,2,3})` → 3 |
| `cap(s)` | Capacity | `cap(s)` |
| `append(s, v...)` | Add elements | `append([]int{1}, 2, 3)` |
| `copy(dst, src)` | Copy slice | `copy(dst, src)` |

### Variable Declaration Quick Ref

| Syntax | Type | Scope | Notes |
|--------|------|-------|-------|
| `var x int` | Explicit | Package/Function | Zero value: 0 |
| `x := 10` | Inferred | Function only | Must be inside function |
| `const x = 10` | Inferred | Package/Function | Immutable |
| `var x, y int` | Explicit | Package/Function | Multiple variables |

---

## Best Practices

✅ **DO:**
- Use named return values for clarity
- Handle errors immediately
- Use meaningful variable names
- Keep functions small and focused
- Use interfaces for abstraction
- Use pointers for large structs
- Close resources with defer

❌ **DON'T:**
- Ignore errors silently
- Use global variables extensively
- Create deeply nested functions
- Panic in libraries (return errors instead)
- Use `interface{}` when specific type works
- Return nil slices instead of empty slices
- Modify loop variables in range loop closures

---

## Useful Packages

- `fmt` - Formatting and printing
- `strings` - String operations
- `strconv` - String conversions
- `io` - Input/output
- `os` - Operating system
- `time` - Time and date
- `math` - Mathematical functions
- `sort` - Sorting
- `sync` - Concurrency primitives
- `encoding/json` - JSON encoding/decoding

---

## Summary

This guide covers Go's fundamental concepts. Practice with small programs and gradually build more complex applications. Remember:

1. **Variables** - Clear, typed, with zero values
2. **Functions** - First-class, composable, explicit error handling
3. **Collections** - Arrays (fixed), Slices (dynamic), Maps (key-value)
4. **Control Flow** - Powerful but simple syntax
5. **Interfaces** - Key to Go's design philosophy
6. **Errors** - Explicit handling, no exceptions
7. **Concurrency** - Goroutines and channels (advanced topic)

Happy coding in Go! 🚀
