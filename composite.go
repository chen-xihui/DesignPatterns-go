package designpatterns

import (
	"fmt"
)

// ========== 组合模式 (Composite Pattern) ==========
// 组合模式将对象组合成树形结构以表�?部分-整体"的层次结构。组合模式使得用户对单个对象和组合对象的使用具有一致性�?// 组合模式是一种结构型设计模式，它允许你将对象组合成树形结构来表示部分-整体的层次结构�?//
// 优势�?// 1. 简化客户端代码：客户端可以一致地处理单个对象和组合对�?// 2. 易于增加新类型的组件：新增加的组件类不需要修改现有代�?// 3. 符合开闭原则：对扩展开放，对修改关�?// 4. 灵活的树形结构：可以灵活地表示复杂的对象层次结构
// 5. 统一了对象和组合对象的接口：客户端只需要与组件接口交互
//
// 劣势�?// 1. 可能使设计更一般化：组合模式可能使设计过于一般化
// 2. 增加了复杂性：管理组件层次可能增加代码复杂�?// 3. 约束条件可能被绕过：组件和组合对象的区别可能在运行时被忽�?// 4. 遍历开销：如果对象结构很大，遍历可能会消耗大量资�?// 5. 类型检查问题：客户端代码可能需要进行类型检查来区分组件类型
//
// 适用场景�?// 1. 当希望表示对象的部分-整体层次结构�?// 2. 希望客户端能够一致地处理单个对象和组合对象时
// 3. 当希望构建复杂的树形结构�?// 4. 当希望简化客户端代码�?// 5. 当需要以相同方式处理整个树结构和树中的单个节点时

// ========== 不使用设计模式的劣势 ==========

// 问题：需要区分叶子节点和容器节点，客户端代码复杂
type FileNode struct {
	name string
	size int64
}

type DirectoryNode struct {
	name     string
	children []interface{} // 问题：可以包含任意类�?}

type FileSystemVisitor struct{}

func (v *FileSystemVisitor) VisitFile(file *FileNode) {
	fmt.Printf("文件: %s (%d bytes)\n", file.name, file.size)
}

func (v *FileSystemVisitor) VisitDirectory(dir *DirectoryNode) {
	fmt.Printf("目录: %s (包含%d个项�?\n", dir.name, len(dir.children))

	for _, child := range dir.children {
		if file, ok := child.(*FileNode); ok {
			v.VisitFile(file)
		} else if dir, ok := child.(*DirectoryNode); ok {
			v.VisitDirectory(dir)
		}
	}
}

// 问题：客户端需要知道具体类型才能操�?func ProcessFileSystemBad(node interface{}) {
	switch n := node.(type) {
	case *FileNode:
		fmt.Printf("处理文件: %s\n", n.name)
	case *DirectoryNode:
		fmt.Printf("处理目录: %s\n", n.name)
		for _, child := range n.children {
			ProcessFileSystemBad(child) // 递归调用，但需要类型转�?		}
	}
}

// ========== 使用设计模式的改�?==========

// 组件接口：定义通用的文件树操作
type FileSystemComponent interface {
	Display(indent string)
	GetSize() int64
	GetName() string
	Add(component FileSystemComponent)
	Remove(component FileSystemComponent)
	GetChild(index int) FileSystemComponent
}

// 叶子节点：文�?type File struct {
	name string
	size int64
}

func NewFile(name string, size int64) *File {
	return &File{name: name, size: size}
}

func (f *File) Display(indent string) {
	fmt.Printf("%s📄 %s (%d bytes)\n", indent, f.name, f.size)
}

func (f *File) GetSize() int64 {
	return f.size
}

func (f *File) GetName() string {
	return f.name
}

func (f *File) Add(component FileSystemComponent) {
	fmt.Println("无法向文件添加组�?)
}

func (f *File) Remove(component FileSystemComponent) {
	fmt.Println("无法从文件移除组�?)
}

func (f *File) GetChild(index int) FileSystemComponent {
	return nil
}

// 容器节点：目�?type Directory struct {
	name     string
	children []FileSystemComponent
}

func NewDirectory(name string) *Directory {
	return &Directory{name: name, children: make([]FileSystemComponent, 0)}
}

func (d *Directory) Display(indent string) {
	fmt.Printf("%s📁 %s/\n", indent, d.name)

	for _, child := range d.children {
		child.Display(indent + "  ")
	}
}

func (d *Directory) GetSize() int64 {
	var totalSize int64
	for _, child := range d.children {
		totalSize += child.GetSize()
	}
	return totalSize
}

func (d *Directory) GetName() string {
	return d.name
}

func (d *Directory) Add(component FileSystemComponent) {
	d.children = append(d.children, component)
}

func (d *Directory) Remove(component FileSystemComponent) {
	for i, child := range d.children {
		if child == component {
			d.children = append(d.children[:i], d.children[i+1:]...)
			break
		}
	}
}

func (d *Directory) GetChild(index int) FileSystemComponent {
	if index >= 0 && index < len(d.children) {
		return d.children[index]
	}
	return nil
}

// ========== 实际应用场景 ==========

// 菜单系统
type MenuComponent interface {
	Add(component MenuComponent)
	Remove(component MenuComponent)
	GetChild(index int) MenuComponent
	Display(indent string)
	GetName() string
	GetPrice() float64
}

// 菜单�?type MenuItem struct {
	name        string
	description string
	price       float64
}

func NewMenuItem(name, description string, price float64) *MenuItem {
	return &MenuItem{
		name:        name,
		description: description,
		price:       price,
	}
}

func (m *MenuItem) Add(component MenuComponent) {
	fmt.Println("菜单项不能添加子�?)
}

func (m *MenuItem) Remove(component MenuComponent) {
	fmt.Println("菜单项不能移除子�?)
}

func (m *MenuItem) GetChild(index int) MenuComponent {
	return nil
}

func (m *MenuItem) Display(indent string) {
	fmt.Printf("%s%s - %s - ¥%.2f\n", indent, m.name, m.description, m.price)
}

func (m *MenuItem) GetName() string {
	return m.name
}

func (m *MenuItem) GetPrice() float64 {
	return m.price
}

// 菜单容器
type Menu struct {
	name       string
	components []MenuComponent
}

func NewMenu(name string) *Menu {
	return &Menu{name: name, components: make([]MenuComponent, 0)}
}

func (m *Menu) Add(component MenuComponent) {
	m.components = append(m.components, component)
}

func (m *Menu) Remove(component MenuComponent) {
	for i, comp := range m.components {
		if comp == component {
			m.components = append(m.components[:i], m.components[i+1:]...)
			break
		}
	}
}

func (m *Menu) GetChild(index int) MenuComponent {
	if index >= 0 && index < len(m.components) {
		return m.components[index]
	}
	return nil
}

func (m *Menu) Display(indent string) {
	fmt.Printf("%s%s/\n", indent, m.name)

	for _, component := range m.components {
		component.Display(indent + "  ")
	}
}

func (m *Menu) GetName() string {
	return m.name
}

func (m *Menu) GetPrice() float64 {
	var totalPrice float64
	for _, component := range m.components {
		totalPrice += component.GetPrice()
	}
	return totalPrice
}

// 组织架构系统
type EmployeeComponent interface {
	Display(indent string)
	GetName() string
	GetSalary() float64
	Add(employee EmployeeComponent)
}

type Employee struct {
	name   string
	salary float64
}

func NewEmployee(name string, salary float64) *Employee {
	return &Employee{name: name, salary: salary}
}

func (e *Employee) Display(indent string) {
	fmt.Printf("%s👤 %s - ¥%.2f\n", indent, e.name, e.salary)
}

func (e *Employee) GetName() string {
	return e.name
}

func (e *Employee) GetSalary() float64 {
	return e.salary
}

func (e *Employee) Add(employee EmployeeComponent) {
	fmt.Println("员工不能有下�?)
}

type Department struct {
	name      string
	employees []EmployeeComponent
}

func NewDepartment(name string) *Department {
	return &Department{name: name, employees: make([]EmployeeComponent, 0)}
}

func (d *Department) Display(indent string) {
	fmt.Printf("%s🏢 %s/\n", indent, d.name)

	totalSalary := 0.0
	for _, employee := range d.employees {
		employee.Display(indent + "  ")
		totalSalary += employee.GetSalary()
	}
	fmt.Printf("%s  部门总薪�? ¥%.2f\n", indent, totalSalary)
}

func (d *Department) GetName() string {
	return d.name
}

func (d *Department) GetSalary() float64 {
	var totalSalary float64
	for _, employee := range d.employees {
		totalSalary += employee.GetSalary()
	}
	return totalSalary
}

func (d *Department) Add(employee EmployeeComponent) {
	d.employees = append(d.employees, employee)
}

// UI组件系统
type UIComponent interface {
	Render()
	Add(component UIComponent)
	Remove(component UIComponent)
	GetChild(index int) UIComponent
}

// 基础UI组件
type BaseUIComponent struct {
	name string
}

func NewBaseUIComponent(name string) *BaseUIComponent {
	return &BaseUIComponent{name: name}
}

func (c *BaseUIComponent) Render() {
	fmt.Printf("渲染组件: %s\n", c.name)
}

func (c *BaseUIComponent) Add(component UIComponent) {
	fmt.Println("基础组件不能添加子组�?)
}

func (c *BaseUIComponent) Remove(component UIComponent) {
	fmt.Println("基础组件不能移除子组�?)
}

func (c *BaseUIComponent) GetChild(index int) UIComponent {
	return nil
}

func (c *BaseUIComponent) GetName() string {
	return c.name
}

// 容器UI组件
type UIContainer struct {
	name     string
	children []UIComponent
}

func NewUIContainer(name string) *UIContainer {
	return &UIContainer{name: name, children: make([]UIComponent, 0)}
}

func (c *UIContainer) Render() {
	fmt.Printf("渲染容器: %s\n", c.name)

	for _, child := range c.children {
		child.Render()
	}
}

func (c *UIContainer) Add(component UIComponent) {
	c.children = append(c.children, component)
}

func (c *UIContainer) Remove(component UIComponent) {
	for i, child := range c.children {
		if child == component {
			c.children = append(c.children[:i], c.children[i+1:]...)
			break
		}
	}
}

func (c *UIContainer) GetChild(index int) UIComponent {
	if index >= 0 && index < len(c.children) {
		return c.children[index]
	}
	return nil
}

func (c *UIContainer) GetName() string {
	return c.name
}

// 具体的UI组件
type CompositeButton struct {
	*BaseUIComponent
	text string
}

func NewButton(text string) *CompositeButton {
	return &CompositeButton{
		BaseUIComponent: NewBaseUIComponent("Button"),
		text:            text,
	}
}

func (b *CompositeButton) Render() {
	fmt.Printf("渲染按钮: %s\n", b.text)
}

type TextField struct {
	*BaseUIComponent
	placeholder string
}

func NewTextField(placeholder string) *TextField {
	return &TextField{
		BaseUIComponent: NewBaseUIComponent("TextField"),
		placeholder:     placeholder,
	}
}

func (t *TextField) Render() {
	fmt.Printf("渲染文本�? %s\n", t.placeholder)
}

// ========== 辅助函数 ==========

func DisplayFileSystem(component FileSystemComponent, indent string) {
	component.Display(indent)
}

func DisplayMenu(menu MenuComponent, indent string) {
	menu.Display(indent)
}

func DisplayOrganization(emp EmployeeComponent, indent string) {
	emp.Display(indent)
}

// ========== 演示函数 ==========

func demonstrateCompositeWithoutPattern() {
	fmt.Println("\n=== 不使用设计模式的劣势 ===")

	// 创建文件树结�?	file1 := &FileNode{name: "readme.txt", size: 1024}
	file2 := &FileNode{name: "main.go", size: 2048}

	dir1 := &DirectoryNode{name: "src"}
	dir1.children = append(dir1.children, file2)

	root := &DirectoryNode{name: "project"}
	root.children = append(root.children, file1)
	root.children = append(root.children, dir1)

	// 访问文件�?	visitor := &FileSystemVisitor{}
	visitor.VisitDirectory(root)

	fmt.Println("问题�?)
	fmt.Println("1. 客户端需要区分叶子节点和容器节点")
	fmt.Println("2. 需要类型转换和类型检�?)
	fmt.Println("3. 添加新类型的节点需要修改访问�?)
	fmt.Println("4. 代码复杂，难以维护和扩展")
	fmt.Println("5. 违反里氏替换原则")
}

func demonstrateCompositeWithPattern() {
	fmt.Println("\n=== 使用设计模式的优�?===")

	// 文件系统演示
	fmt.Println("1. 文件系统:")

	// 创建文件
	file1 := NewFile("readme.txt", 1024)
	file2 := NewFile("main.go", 2048)
	file3 := NewFile("config.json", 512)

	// 创建目录
	srcDir := NewDirectory("src")
	srcDir.Add(file2)

	docsDir := NewDirectory("docs")
	docsDir.Add(file3)

	rootDir := NewDirectory("project")
	rootDir.Add(file1)
	rootDir.Add(srcDir)
	rootDir.Add(docsDir)

	// 显示整个文件�?	rootDir.Display("")

	fmt.Printf("\n项目总大�? %d bytes\n", rootDir.GetSize())

	// 移除文件并重新显�?	fmt.Println("\n移除main.go�?")
	rootDir.Remove(file2)
	rootDir.Display("")

	// 菜单系统演示
	fmt.Println("\n2. 菜单系统:")

	// 创建菜单�?	burger := NewMenuItem("汉堡�?, "美味的牛肉汉�?, 25.50)
	fries := NewMenuItem("薯条", "金黄酥脆薯条", 12.00)
	cola := NewMenuItem("可乐", "清爽可口可乐", 8.00)

	// 创建子菜�?	drinksMenu := NewMenu("饮料")
	drinksMenu.Add(cola)

	// 创建主菜�?	mainMenu := NewMenu("主食")
	mainMenu.Add(burger)
	mainMenu.Add(fries)

	fullMenu := NewMenu("餐厅菜单")
	fullMenu.Add(mainMenu)
	fullMenu.Add(drinksMenu)

	fullMenu.Display("")

	// 组织架构演示
	fmt.Println("\n3. 组织架构:")

	// 创建员工
	ceo := NewEmployee("张三", 50000)
	cto := NewEmployee("李四", 40000)
	dev1 := NewEmployee("王五", 20000)
	dev2 := NewEmployee("赵六", 18000)

	// 创建部门
	techDept := NewDepartment("技术部")
	techDept.Add(cto)
	techDept.Add(dev1)
	techDept.Add(dev2)

	company := NewDepartment("总公�?)
	company.Add(ceo)
	company.Add(techDept)

	company.Display("")

	// UI组件系统演示
	fmt.Println("\n4. UI组件系统:")

	// 创建基础UI组件
	button1 := NewButton("登录")
	textField := NewTextField("请输入用户名")
	button2 := NewButton("注册")

	// 创建容器
	formContainer := NewUIContainer("登录表单")
	formContainer.Add(button1)
	formContainer.Add(textField)

	pageContainer := NewUIContainer("页面")
	pageContainer.Add(formContainer)
	pageContainer.Add(button2)

	pageContainer.Render()
}

