## 短赋值语句
在函数中，短赋值语句 := 可在隐式确定类型的 var 声明中使用。

函数外的每个语句都 **必须** 以关键字开始（var、func 等），因此 := 结构不能在函数外使用。

常量不能用 := 语法声明。

## if 和简短语句
和 for 一样，if 语句可以在条件表达式前执行一个简短语句。该语句声明的变量作用域仅在 if 及 else 之内。
```
func pow(x, n, lim float64) float64 {
	if v := math.Pow(x, n); v < lim {
		return v
  } else {
    # %g 是自动使用%f及%e
		fmt.Printf("%g >= %g\n", v, lim)
	}
	return lim
}
```

## defer 推迟
defer 语句会将函数推迟到外层函数返回之后执行,先进后出

推迟调用的函数其参数会立即求值，但直到外层函数返回前该函数都不会被调用。

## 指针
指针保存了值的内存地址。
类型 *T 是指向 T 类型值的指针，其零值为 nil。
& 操作符会生成一个指向其操作数的指针。
* 操作符表示指针指向的底层值。

## 结构体(struct)
一个 结构体（struct）就是一组 字段（field）。
```
type Vertex struct {
	X int
	Y int
}
# 创建方式
var v1 = Vertex{1,2}
var v2 = Vertex{1} # Y 为默认值
var v3 = Vertex{Y: 1} # X为默认值
```

结构体字段可通过结构体指针来访问如：`(*p).X` p 为结构体指针,也允许我们使用隐式解引用，直接写 `p.X` 就可以


## 数组
[n]T 表示n个类型为T的值
将变量 a 声明为拥有 10 个整数的数组:
```
var a [10]int
primes := [6]int{2, 3, 5, 7, 11, 13}
```
数组字面量：
`[3]bool{true, true, false}`

## 切片
每个数组的大小都是固定的。而切片则为数组元素提供了动态大小的、灵活的视角。 在实践中，切片比数组更常用，
类型 []T 表示一个元素类型为 T 的切片
切片通过两个下标来界定，一个下界和一个上界，二者以冒号分隔：`a[low : high]` 表示选出一个半闭半开区间，包括第一个元素，到 `high - 1` 个元素

切片类似数组的引用,切片并不存储任何数据，它只是描述了底层数组中的一段。
更改切片的元素会修改其底层数组中对应的元素。
和它共享底层数组的切片都会观测到这些修改。

创建一个和上面相同的数组，然后再构建一个引用了它的切片：
字面量切片：
`[]bool{true, true, false}`
用make创建切片，这也是创建动态数组的方式， make 函数会分配一个元素为0值的数组并返回一个引用它的切片
```
a := make([]int, 5) // len(a) = 5
a := make([]int, 0, 5) // len(a)=0, cap(b)=5
a = a[:cap(a)] // len(a)=5, cap(a) = 5
a = a[1:] // len(a)=4, cap(a) = 4
```



### 切片的默认行为

切片下界的默认值为 0，上界则是该切片的长度。
数组
```
var a [10]int
```
以下切片表达式和它是等价
```
a[0:10]
a[:10]
a[0:]
a[:]
```
### 切片的长度与容量
切片拥有 长度 和 容量。
切片的长度就是它所包含的元素个数。
切片的容量是从它的第一个元素开始数，到其底层数组元素末尾的个数。
切片 s 的长度和容量可通过表达式 len(s) 和 cap(s) 来获取。
可以通过重新切片来扩展一个切片，给它提供足够的容量

## 映射 map

```
type Vertex struct{
  Lat, Long float64
}
// 字面量,映射的字面量和结构体类似，只不过必须有键名。

var m = map[string]Vertex{
	"Bell Labs": Vertex{
		40.68433, -74.39967,
	},
	"Google": Vertex{
		37.42202, -122.08408,
	},
}

// make
m = make(map[string]Vertex)
```

## 函数
函数也是值。它们可以像其他值一样传递。函数值可以用作函数的参数或返回值。
`func(x,y float64) float{ return 0}` 就是一样函数值，且是一个匿名函数或闭包， 闭包绑定了当前上下文
```
func adder() func(int) int {
	sum := 0
	return func(x int) int {
		sum += x
		return sum
	}
}

func main() {
	pos, neg := adder(), adder()
	for i := 0; i < 10; i++ {
		fmt.Println(
			pos(i),
			neg(-2*i),
		)
	}
}
```

## 方法
方法只是个带接收者参数的函数。
Go 没有类。不过你可以为类型定义方法。方法就是一类带特殊的 接收者 参数的函数。
函数的参数类型严格，方法接收者值与指针会被Go灵活解释
Abs 方法拥有一个名字为 v，类型为 Vertex 的接收者。
```
func (v Vertex) Abs() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}
```
### 接收者的类型定义和方法声明必须在同一包内
```
type MyFloat float64

func (f MyFloat) Abs() float64 {
	if f < 0 {
		return float64(-f)
	}
	return float64(f)
}
```
### 接收者为指针的方法调用时，接收者如果为一个值而非指针，会把值解释为指针, 反之也一样
```
v.Scale(5) -> (&v).Scale(5) // v 为值， Scale 的接收者为指针
v.Scale(5) -> (*v).Scale(5) // v 为指针， Scale 的接收者为值

```

## 接口与隐式实现
类型通过实现一个接口的所有方法来实现该接口

## 打印格式化
```
package main
import "fmt"
func main(){
    fmt.Printf("%T, %d \n",123, 123) //int, 123
    fmt.Printf("%T, %5d \n",123, 123) //int,   123
    fmt.Printf("%T, %05d \n",123, 123) //int, 00123
    fmt.Printf("%T, %b \n",123, 123) //int, 1111011
    fmt.Printf("%T, %o \n",123, 123) //int, 173
    fmt.Printf("%T, %c \n",98, 98) //int, b
    fmt.Printf("%T, %q \n",98, 98) //int, 'b'
    fmt.Printf("%T, %x \n",123, 123) //int, 7b
    fmt.Printf("%T, %X \n",123, 123) //int, 7B
    fmt.Printf("%T, %U \n",'王', '王') //int32, U+738B
		fmt.Printf("%b \n",123.23433) //8671845041675824p-46
    fmt.Printf("%f \n",123.2) //123.200000
    fmt.Printf("%.2f \n",123.22222) //123.22
    fmt.Printf("%e \n",123.22222) //1.232222e+02
    fmt.Printf("%E \n",123.22222) //1.232222E+02
    fmt.Printf("%.1e \n",123.22222) //1.2e+02
    fmt.Printf("%F \n",123.22222) //123.222220
    fmt.Printf("%g \n",123.22222) //123.22222
    fmt.Printf("%G \n",123.22222) //123.22222
}
```



