一个能落地的心智模型
把 *ErrorInfo 想成 「装门牌号的盒子」：

盒子类型叫 *ErrorInfo（只能装门牌号或空）
&ErrorInfo{...} = 盖一栋楼，把门牌号写进盒子
nil = 盒子是空的，没有门牌
赋值 = 把门牌号抄到另一个盒子（还是指向同一栋楼）
你不需要先搞懂底层内存；先接受：

引用本身也是一种可传递、可赋值的值；Go 只是给这种值起了类型名 *T。

*ErrorInfo 不是「神秘语法」，就是一种类型名字，读作：

一种值：要么是 nil，要么是某个 ErrorInfo 的地址。

既然是类型，当然可以：

声明变量：var e *ErrorInfo
当结构体字段：Error *ErrorInfo
赋值：e = &ErrorInfo{...} 或 e = nil