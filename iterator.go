package designpatterns

import (
	"fmt"
	"sort"
	"strings"
)

// ========== 迭代器模�?(Iterator Pattern) ==========
// 迭代器模式提供一种方法顺序访问一个聚合对象中各个元素，而又不暴露该对象的内部表示�?// 迭代器模式允许客户端遍历一个聚合对象，而不需要知道该对象的内部结构�?//
// 优势�?// 1. 简化集合接口：集合类不需要提供遍历接�?// 2. 封装遍历逻辑：遍历逻辑被封装在迭代器中
// 3. 支持多种遍历方式：可以提供多种迭代器实现不同的遍历方�?// 4. 分离数据和遍历：集合类专注于存储数据，迭代器负责遍历
// 5. 支持并发访问：多个迭代器可以同时遍历同一个集�?//
// 劣势�?// 1. 增加额外类：需要创建迭代器�?// 2. 可能增加系统复杂性：引入额外的抽象层
// 3. 性能开销：迭代器可能会增加额外的性能开销
// 4. 代码冗余：如果集合简单，可能不需要迭代器模式
// 5. 可能增加开发时间：需要实现额外的迭代器接�?//
// 适用场景�?// 1. 当需要遍历一个集合对象而不暴露其内部结构时
// 2. 当需要支持多种遍历方式时
// 3. 当需要为不同的数据结构提供统一的遍历接口时
// 4. 当需要简化集合接口时
// 5. 当需要支持并发访问集合时

// ========== 不使用设计模式的劣势 ==========

// 问题1：直接暴露内部数据结�?
type BookCollectionBad struct {
	books []string
}

func NewBookCollectionBad() *BookCollectionBad {
	return &BookCollectionBad{
		books: []string{
			"设计模式",
			"Go语言实战",
			"深入理解计算机系�?,
			"算法导论",
			"代码大全",
		},
	}
}

func (c *BookCollectionBad) GetBooks() []string {
	return c.books // 直接暴露内部结构，违反封装原�?}

func (c *BookCollectionBad) AddBook(book string) {
	c.books = append(c.books, book)
}

// 问题2：遍历逻辑与集合类耦合
func DisplayBooksBad(collection *BookCollectionBad) {
	fmt.Println("遍历书籍集合:")
	for i, book := range collection.books {
		fmt.Printf("%d. %s\n", i+1, book)
	}
}

func FindBookBad(collection *BookCollectionBad, keyword string) {
	fmt.Printf("查找包含 '%s' 的书�?\n", keyword)
	for _, book := range collection.books {
		if strings.Contains(book, keyword) {
			fmt.Printf("找到: %s\n", book)
		}
	}
}

// 问题3：无法同时多次遍历同一集合
func DemoIteratorBadImplementation() {
	fmt.Println("\n==== 不使用迭代器模式的问�?====")

	collection := NewBookCollectionBad()

	// 问题1：直接访问内部结�?	fmt.Println("1. 直接访问内部结构:")
	books := collection.GetBooks()
	for i, book := range books {
		fmt.Printf("%d. %s\n", i+1, book)
	}

	// 问题2：遍历逻辑与集合类耦合
	fmt.Println("\n2. 遍历逻辑与集合类耦合:")
	DisplayBooksBad(collection)

	// 问题3：无法同时多次遍历同一集合
	fmt.Println("\n3. 无法同时多次遍历同一集合:")
	// 尝试同时遍历两次会出�?	for _, book := range collection.books {
		fmt.Printf("第一次遍�? %s\n", book)
	}
	for _, book := range collection.books {
		fmt.Printf("第二次遍�? %s\n", book)
	}
}

// ========== 使用设计模式的改�?==========

// 1. 迭代器接�?type Iterator interface {
	HasNext() bool
	Next() interface{}
	Current() interface{}
}

// 2. 集合接口
type Aggregate interface {
	CreateIterator() Iterator
}

// 3. 具体集合 - 图书集合
type BookCollection struct {
	books []string
}

func NewBookCollection() *BookCollection {
	return &BookCollection{
		books: []string{
			"设计模式",
			"Go语言实战",
			"深入理解计算机系�?,
			"算法导论",
			"代码大全",
		},
	}
}

func (c *BookCollection) AddBook(book string) {
	c.books = append(c.books, book)
}

func (c *BookCollection) CreateIterator() Iterator {
	return NewBookIterator(c)
}

func (c *BookCollection) GetBooks() []string {
	return c.books
}

// 4. 具体迭代�?- 图书迭代�?type BookIterator struct {
	collection *BookCollection
	position   int
}

func NewBookIterator(collection *BookCollection) *BookIterator {
	return &BookIterator{
		collection: collection,
		position:   0,
	}
}

func (i *BookIterator) HasNext() bool {
	return i.position < len(i.collection.books)
}

func (i *BookIterator) Next() interface{} {
	if !i.HasNext() {
		return nil
	}

	book := i.collection.books[i.position]
	i.position++
	return book
}

func (i *BookIterator) Current() interface{} {
	if i.position >= len(i.collection.books) {
		return nil
	}

	return i.collection.books[i.position]
}

// 5. 反向迭代�?type ReverseBookIterator struct {
	collection *BookCollection
	position   int
}

func NewReverseBookIterator(collection *BookCollection) *ReverseBookIterator {
	return &ReverseBookIterator{
		collection: collection,
		position:   len(collection.books) - 1,
	}
}

func (i *ReverseBookIterator) HasNext() bool {
	return i.position >= 0
}

func (i *ReverseBookIterator) Next() interface{} {
	if !i.HasNext() {
		return nil
	}

	book := i.collection.books[i.position]
	i.position--
	return book
}

func (i *ReverseBookIterator) Current() interface{} {
	if i.position < 0 {
		return nil
	}

	return i.collection.books[i.position]
}

// 6. 过滤迭代�?type FilterBookIterator struct {
	collection *BookCollection
	keyword    string
	position   int
	filtered   []string
}

func NewFilterBookIterator(collection *BookCollection, keyword string) *FilterBookIterator {
	filtered := make([]string, 0)

	// 预过�?	for _, book := range collection.books {
		if strings.Contains(book, keyword) {
			filtered = append(filtered, book)
		}
	}

	return &FilterBookIterator{
		collection: collection,
		keyword:    keyword,
		position:   0,
		filtered:   filtered,
	}
}

func (i *FilterBookIterator) HasNext() bool {
	return i.position < len(i.filtered)
}

func (i *FilterBookIterator) Next() interface{} {
	if !i.HasNext() {
		return nil
	}

	book := i.filtered[i.position]
	i.position++
	return book
}

func (i *FilterBookIterator) Current() interface{} {
	if i.position >= len(i.filtered) {
		return nil
	}

	return i.filtered[i.position]
}

// 7. 聚合类支持多种迭代器
type BookCollectionWithIterators struct {
	books []string
}

func NewBookCollectionWithIterators() *BookCollectionWithIterators {
	return &BookCollectionWithIterators{
		books: []string{
			"设计模式",
			"Go语言实战",
			"深入理解计算机系�?,
			"算法导论",
			"代码大全",
		},
	}
}

func (c *BookCollectionWithIterators) AddBook(book string) {
	c.books = append(c.books, book)
}

func (c *BookCollectionWithIterators) CreateIterator() Iterator {
	return NewBookIterator(c)
}

func (c *BookCollectionWithIterators) CreateReverseIterator() Iterator {
	return NewReverseBookIterator(c)
}

func (c *BookCollectionWithIterators) CreateFilteredIterator(keyword string) Iterator {
	return NewFilterBookIterator(c, keyword)
}

func (c *BookCollectionWithIterators) GetBooks() []string {
	return c.books
}

// 8. 辅助函数：遍历集�?func DisplayCollection(iterator Iterator) {
	fmt.Println("遍历集合:")
	for iterator.HasNext() {
		book := iterator.Next()
		if book != nil {
			fmt.Printf("- %s\n", book)
		}
	}
}

// ========== 演示函数 ==========

// 演示基本迭代器功�?func DemoBasicIterator() {
	fmt.Println("\n==== 基本迭代器演�?====")

	collection := NewBookCollection()
	iterator := collection.CreateIterator()

	DisplayCollection(iterator)
}

// 演示反向迭代�?func DemoReverseIterator() {
	fmt.Println("\n==== 反向迭代器演�?====")

	collection := NewBookCollection()
	iterator := NewReverseBookIterator(collection)

	DisplayCollection(iterator)
}

// 演示过滤迭代�?func DemoFilterIterator() {
	fmt.Println("\n==== 过滤迭代器演�?====")

	collection := NewBookCollection()
	iterator := NewFilterBookIterator(collection, "Go")

	DisplayCollection(iterator)
}

// 演示同时遍历同一集合多次
func DemoMultipleIterators() {
	fmt.Println("\n==== 同时遍历同一集合多次 ====")

	collection := NewBookCollection()

	// 同时使用正向和反向迭代器
	iterator1 := collection.CreateIterator()
	iterator2 := NewReverseBookIterator(collection)

	fmt.Println("正向遍历:")
	for i := 0; iterator1.HasNext() && i < 3; i++ {
		book := iterator1.Next()
		if book != nil {
			fmt.Printf("  线程1: %s\n", book)
		}
	}

	fmt.Println("反向遍历:")
	for i := 0; iterator2.HasNext() && i < 3; i++ {
		book := iterator2.Next()
		if book != nil {
			fmt.Printf("  线程2: %s\n", book)
		}
	}
}

// 演示使用集合的迭代器方法
func DemoCollectionWithIterators() {
	fmt.Println("\n==== 集合迭代器方法演�?====")

	collection := NewBookCollectionWithIterators()

	fmt.Println("1. 正向迭代:")
	iterator := collection.CreateIterator()
	DisplayCollection(iterator)

	fmt.Println("\n2. 反向迭代:")
	reverseIterator := collection.CreateReverseIterator()
	DisplayCollection(reverseIterator)

	fmt.Println("\n3. 过滤迭代:")
	filterIterator := collection.CreateFilteredIterator("Go")
	DisplayCollection(filterIterator)
}

// 演示自定义比较器
func DemoCustomComparator() {
	fmt.Println("\n==== 自定义比较器演示 ====")

	collection := NewBookCollection()
	collection.AddBook("Go语言从入门到精�?)
	collection.AddBook("Go Web编程")
	collection.AddBook("算法导论")
	collection.AddBook("Go并发编程实战")

	// 按书名长度排�?	books := collection.GetBooks()
	sort.Slice(books, func(i, j int) bool {
		return len(books[i]) < len(books[j])
	})

	fmt.Println("按书名长度排序后的书�?")
	for i, book := range books {
		fmt.Printf("%d. %s (长度: %d)\n", i+1, book, len(book))
	}
}

// 主演示函�?func DemoIteratorPattern() {
	fmt.Println("========== 迭代器模式演�?==========")

	DemoIteratorBadImplementation()
	DemoBasicIterator()
	DemoReverseIterator()
	DemoFilterIterator()
	DemoMultipleIterators()
	DemoCollectionWithIterators()
	DemoCustomComparator()

	fmt.Println("\n========== 迭代器模式优点总结 ==========")
	fmt.Println("1. 简化集合接口，隐藏遍历细节")
	fmt.Println("2. 支持多种遍历方式（正向、反向、过滤等�?)
	fmt.Println("3. 支持同时遍历同一集合多次")
	fmt.Println("4. 符合单一职责原则，遍历逻辑与集合分�?)
	fmt.Println("5. 符合开闭原则，可添加新迭代器无需修改集合")
}

