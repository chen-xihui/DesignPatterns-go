package designpatterns

import (
	"fmt"
	"math"
)

// ========== 访问者模�?(Visitor Pattern) ==========
// 访问者模式表示一个作用于某对象结构中的各元素的操作。它使你可以在不改变各元素类的前提下定义作用于这些元素的新操作�?// 访问者模式将数据的操作和数据的结构分离，使得在不改变数据结构的前提下可以添加新的操作�?//
// 优势�?// 1. 易于添加新操作：添加新的操作只需要添加新的访问者类
// 2. 分离数据和操作：将数据结构和操作分离，提高代码的可维护�?// 3. 遵循单一职责原则：将相关的操作集中在一个访问者类�?// 4. 累积状态：访问者可以在遍历过程中累积状�?// 5. 适用于复杂对象结构：当对象结构很复杂且经常变化时，使用访问者模式特别有�?//
// 劣势�?// 1. 破坏封装性：访问者需要访问对象的内部状态，这可能破坏封装�?// 2. 违反开闭原则：如果元素类发生变化，所有访问者都需要修�?// 3. 具体元素依赖访问者：具体元素需要提供具体的方法供访问者调�?// 4. 增加了系统的复杂性：需要引入访问者接口和具体的访问者类
// 5. 访问者操作依赖于元素的状态：元素状态的变化可能影响访问者的行为
//
// 适用场景�?// 1. 当一个对象结构包含很多类对象，它们有不同的接口，而你想对这些对象实施一些依赖于其具体类的操�?// 2. 当对一个对象结构中的对象进行很多不同的并且不相关的操作，而你想避免让这些操作"污染"这些对象的类
// 3. 当定义对象结构的类很少改变，但经常需要在此结构上定义新的操作

// ================ 不使用设计模式的劣势 ================

// 如果不使用访问者模式，我们可能会写出如下代码：
// 图形元素示例
type Shape interface {
	GetType() string
	Draw()
	Accept(visitor ShapeVisitor)
}

type Rectangle struct {
	width  float64
	height float64
}

func (r *Rectangle) GetType() string {
	return "Rectangle"
}

func (r *Rectangle) Draw() {
	fmt.Printf("绘制矩形: �?%.2f, �?%.2f\n", r.width, r.height)
}

func (r *Rectangle) Accept(visitor ShapeVisitor) {
	visitor.VisitRectangle(r)
}

type Circle struct {
	radius float64
}

func (c *Circle) GetType() string {
	return "Circle"
}

func (c *Circle) Draw() {
	fmt.Printf("绘制圆形: 半径=%.2f\n", c.radius)
}

func (c *Circle) Accept(visitor ShapeVisitor) {
	visitor.VisitCircle(c)
}

type Triangle struct {
	side1 float64
	side2 float64
	side3 float64
}

func (t *Triangle) GetType() string {
	return "Triangle"
}

func (t *Triangle) Draw() {
	fmt.Printf("绘制三角�? �?=%.2f, �?=%.2f, �?=%.2f\n", t.side1, t.side2, t.side3)
}

func (t *Triangle) Accept(visitor ShapeVisitor) {
	visitor.VisitTriangle(t)
}

// 访问者接�?type ShapeVisitor interface {
	VisitRectangle(rect *Rectangle)
	VisitCircle(circle *Circle)
	VisitTriangle(triangle *Triangle)
}

// 具体访问�?- 面积计算�?type AreaCalculator struct {
	TotalArea float64
}

func (a *AreaCalculator) VisitRectangle(rect *Rectangle) {
	area := rect.width * rect.height
	fmt.Printf("矩形面积: %.2f\n", area)
	a.TotalArea += area
}

func (a *AreaCalculator) VisitCircle(circle *Circle) {
	area := math.Pi * circle.radius * circle.radius
	fmt.Printf("圆形面积: %.2f\n", area)
	a.TotalArea += area
}

func (a *AreaCalculator) VisitTriangle(triangle *Triangle) {
	// 使用海伦公式计算三角形面�?	s := (triangle.side1 + triangle.side2 + triangle.side3) / 2
	area := math.Sqrt(s * (s - triangle.side1) * (s - triangle.side2) * (s - triangle.side3))
	fmt.Printf("三角形面�? %.2f\n", area)
	a.TotalArea += area
}

// 具体访问�?- 周长计算�?type PerimeterCalculator struct {
	TotalPerimeter float64
}

func (p *PerimeterCalculator) VisitRectangle(rect *Rectangle) {
	perimeter := 2 * (rect.width + rect.height)
	fmt.Printf("矩形周长: %.2f\n", perimeter)
	p.TotalPerimeter += perimeter
}

func (p *PerimeterCalculator) VisitCircle(circle *Circle) {
	perimeter := 2 * math.Pi * circle.radius
	fmt.Printf("圆形周长: %.2f\n", perimeter)
	p.TotalPerimeter += perimeter
}

func (p *PerimeterCalculator) VisitTriangle(triangle *Triangle) {
	perimeter := triangle.side1 + triangle.side2 + triangle.side3
	fmt.Printf("三角形周�? %.2f\n", perimeter)
	p.TotalPerimeter += perimeter
}

// 具体访问�?- 形状描述�?type ShapeDescriber struct{}

func (s *ShapeDescriber) VisitRectangle(rect *Rectangle) {
	fmt.Printf("这是一个矩形，宽度�?%.2f，高度为 %.2f\n", rect.width, rect.height)
}

func (s *ShapeDescriber) VisitCircle(circle *Circle) {
	fmt.Printf("这是一个圆形，半径�?%.2f\n", circle.radius)
}

func (s *ShapeDescriber) VisitTriangle(triangle *Triangle) {
	fmt.Printf("这是一个三角形，三边长度分别为 %.2f�?.2f�?.2f\n",
		triangle.side1, triangle.side2, triangle.side3)
}

// ================ 使用访问者模式的改进实现 ================

// 文件系统元素示例
type FileSystemElement interface {
	GetName() string
	GetSize() int64
	Accept(visitor FileSystemVisitor)
}

type File struct {
	name string
	size int64
}

func (f *File) GetName() string {
	return f.name
}

func (f *File) GetSize() int64 {
	return f.size
}

func (f *File) Accept(visitor FileSystemVisitor) {
	visitor.VisitFile(f)
}

type Directory struct {
	name     string
	elements []FileSystemElement
}

func (d *Directory) GetName() string {
	return d.name
}

func (d *Directory) GetSize() int64 {
	var totalSize int64
	for _, element := range d.elements {
		totalSize += element.GetSize()
	}
	return totalSize
}

func (d *Directory) AddElement(element FileSystemElement) {
	d.elements = append(d.elements, element)
}

func (d *Directory) Accept(visitor FileSystemVisitor) {
	visitor.VisitDirectory(d)
}

// 文件系统访问者接�?type FileSystemVisitor interface {
	VisitFile(file *File)
	VisitDirectory(dir *Directory)
}

// 具体访问�?- 文件大小计算�?type FileSizeCalculator struct {
	TotalSize int64
}

func (f *FileSizeCalculator) VisitFile(file *File) {
	fmt.Printf("文件 %s 大小: %d 字节\n", file.GetName(), file.GetSize())
	f.TotalSize += file.GetSize()
}

func (f *FileSizeCalculator) VisitDirectory(dir *Directory) {
	fmt.Printf("目录 %s 包含以下元素:\n", dir.GetName())
	for _, element := range dir.elements {
		element.Accept(f)
	}
	fmt.Printf("目录 %s 总大�? %d 字节\n\n", dir.GetName(), dir.GetSize())
}

// 具体访问�?- 文件搜索�?type FileSearcher struct {
	SearchPattern string
	FoundFiles    []string
}

func (f *FileSearcher) VisitFile(file *File) {
	if contains(file.GetName(), f.SearchPattern) {
		f.FoundFiles = append(f.FoundFiles, file.GetName())
		fmt.Printf("找到匹配文件: %s\n", file.GetName())
	}
}

func (f *FileSearcher) VisitDirectory(dir *Directory) {
	fmt.Printf("搜索目录 %s:\n", dir.GetName())
	for _, element := range dir.elements {
		element.Accept(f)
	}
	fmt.Println()
}

// 辅助函数 - 检查字符串是否包含模式
func contains(text, pattern string) bool {
	for i := 0; i <= len(text)-len(pattern); i++ {
		if text[i:i+len(pattern)] == pattern {
			return true
		}
	}
	return false
}

// 具体访问�?- 文件结构展示�?type FileStructureDisplayer struct {
	IndentLevel int
}

func (f *FileStructureDisplayer) VisitFile(file *File) {
	indent := ""
	for i := 0; i < f.IndentLevel; i++ {
		indent += "  "
	}
	fmt.Printf("%s📄 %s (%d 字节)\n", indent, file.GetName(), file.GetSize())
}

func (f *FileStructureDisplayer) VisitDirectory(dir *Directory) {
	indent := ""
	for i := 0; i < f.IndentLevel; i++ {
		indent += "  "
	}
	fmt.Printf("%s📁 %s/\n", indent, dir.GetName())

	f.IndentLevel++
	for _, element := range dir.elements {
		element.Accept(f)
	}
	f.IndentLevel--
}

// 计算机组件示�?type ComputerComponent interface {
	Accept(visitor ComputerComponentVisitor)
	Name() string
}

type CPU struct {
	name  string
	cores int
}

func (c *CPU) Accept(visitor ComputerComponentVisitor) {
	visitor.VisitCPU(c)
}

func (c *CPU) Name() string {
	return c.name
}

type Memory struct {
	name string
	size int64
}

func (m *Memory) Accept(visitor ComputerComponentVisitor) {
	visitor.VisitMemory(m)
}

func (m *Memory) Name() string {
	return m.name
}

type HardDrive struct {
	name string
	size int64
}

func (h *HardDrive) Accept(visitor ComputerComponentVisitor) {
	visitor.VisitHardDrive(h)
}

func (h *HardDrive) Name() string {
	return h.name
}

type Computer struct {
	components []ComputerComponent
}

func (c *Computer) AddComponent(component ComputerComponent) {
	c.components = append(c.components, component)
}

func (c *Computer) Accept(visitor ComputerComponentVisitor) {
	visitor.VisitComputer(c)
}

// 计算机组件访问者接�?type ComputerComponentVisitor interface {
	VisitCPU(cpu *CPU)
	VisitMemory(memory *Memory)
	VisitHardDrive(hardDrive *HardDrive)
	VisitComputer(computer *Computer)
}

// 具体访问�?- 性能评估�?type PerformanceEvaluator struct{}

func (p *PerformanceEvaluator) VisitCPU(cpu *CPU) {
	score := cpu.cores * 10
	fmt.Printf("CPU %s (%d �? 性能评分: %d\n", cpu.Name(), cpu.cores, score)
}

func (p *PerformanceEvaluator) VisitMemory(memory *Memory) {
	score := int(memory.size/(1024*1024*1024)) * 5 // GB * 5
	fmt.Printf("内存 %s (%d GB) 性能评分: %d\n", memory.Name(), memory.size/(1024*1024*1024), score)
}

func (p *PerformanceEvaluator) VisitHardDrive(hardDrive *HardDrive) {
	score := int(hardDrive.size/(1024*1024*1024)) * 2 // GB * 2
	fmt.Printf("硬盘 %s (%d GB) 性能评分: %d\n", hardDrive.Name(), hardDrive.size/(1024*1024*1024), score)
}

func (p *PerformanceEvaluator) VisitComputer(computer *Computer) {
	fmt.Println("\n计算机整体性能评估:")
	for _, component := range computer.components {
		component.Accept(p)
	}
	fmt.Println("评估完成!")
}

// 具体访问�?- 兼容性检查器
type CompatibilityChecker struct {
	Issues []string
}

func (c *CompatibilityChecker) VisitCPU(cpu *CPU) {
	if cpu.cores < 4 {
		c.Issues = append(c.Issues, fmt.Sprintf("CPU %s 核心数不足，建议至少4�?, cpu.Name()))
	}
}

func (c *CompatibilityChecker) VisitMemory(memory *Memory) {
	if memory.size < 8*1024*1024*1024 { // 8GB
		c.Issues = append(c.Issues, fmt.Sprintf("内存 %s 容量不足，建议至�?GB", memory.Name()))
	}
}

func (c *CompatibilityChecker) VisitHardDrive(hardDrive *HardDrive) {
	if hardDrive.size < 500*1024*1024*1024 { // 500GB
		c.Issues = append(c.Issues, fmt.Sprintf("硬盘 %s 容量不足，建议至�?00GB", hardDrive.Name()))
	}
}

func (c *CompatibilityChecker) VisitComputer(computer *Computer) {
	fmt.Println("\n兼容性检查结�?")
	if len(c.Issues) == 0 {
		fmt.Println("�?所有组件兼容性良�?)
	} else {
		for _, issue := range c.Issues {
			fmt.Printf("⚠️  %s\n", issue)
		}
	}
}

// ================ 实际应用场景 ================

// 1. 编译器中的抽象语法树(AST)遍历
// 不同的访问者可以对AST进行不同的分析或转换操作

// 2. XML/HTML文档对象模型(DOM)遍历
// 不同的访问者可以对文档元素进行搜索、验证、转换等操作

// 3. 文件系统遍历
// 不同的访问者可以对文件和目录进行搜索、统计、备份等操作

// 4. 图形对象模型
// 不同的访问者可以对图形对象进行渲染、序列化、验证等操作

// 5. 软件架构分析
// 不同的访问者可以对代码结构进行分析、度量、重构等操作

// ================ 演示函数 ================

// 演示不使用设计模式的劣势
func demonstrateWithoutVisitor() {
	fmt.Println("=============== 不使用设计模式的劣势 ================")

	// 图形元素示例
	shapes := []Shape{
		&Rectangle{width: 10, height: 5},
		&Circle{radius: 3},
		&Triangle{side1: 3, side2: 4, side3: 5},
	}

	// 面积计算
	fmt.Println("计算图形面积:")
	areaCalculator := &AreaCalculator{}
	for _, shape := range shapes {
		shape.Accept(areaCalculator)
	}
	fmt.Printf("总面�? %.2f\n\n", areaCalculator.TotalArea)

	// 周长计算
	fmt.Println("计算图形周长:")
	perimeterCalculator := &PerimeterCalculator{}
	for _, shape := range shapes {
		shape.Accept(perimeterCalculator)
	}
	fmt.Printf("总周�? %.2f\n\n", perimeterCalculator.TotalPerimeter)

	// 形状描述
	fmt.Println("描述图形:")
	describer := &ShapeDescriber{}
	for _, shape := range shapes {
		shape.Accept(describer)
		fmt.Println()
	}
}

// 演示使用访问者模式的改进
func demonstrateWithVisitor() {
	fmt.Println("\n=============== 使用访问者模式的改进 ================")

	// 文件系统示例
	fmt.Println("文件系统操作:")

	// 创建文件
	file1 := &File{name: "document.txt", size: 1024}
	file2 := &File{name: "image.jpg", size: 2048000}
	file3 := &File{name: "data.csv", size: 512000}

	// 创建目录
	dir1 := &Directory{name: "Documents"}
	dir2 := &Directory{name: "Pictures"}
	rootDir := &Directory{name: "Root"}

	// 构建文件系统结构
	dir1.AddElement(file1)
	dir2.AddElement(file2)
	rootDir.AddElement(dir1)
	rootDir.AddElement(dir2)
	rootDir.AddElement(file3)

	// 文件大小计算
	fmt.Println("计算文件大小:")
	sizeCalculator := &FileSizeCalculator{}
	rootDir.Accept(sizeCalculator)
	fmt.Printf("文件系统总大�? %d 字节\n\n", sizeCalculator.TotalSize)

	// 文件搜索
	fmt.Println("搜索包含 'doc' 的文�?")
	searcher := &FileSearcher{SearchPattern: "doc"}
	rootDir.Accept(searcher)
	fmt.Printf("找到 %d 个匹配文件\n\n", len(searcher.FoundFiles))

	// 文件结构展示
	fmt.Println("文件系统结构:")
	displayer := &FileStructureDisplayer{}
	rootDir.Accept(displayer)
}

// 演示计算机组件访问�?func demonstrateComputerVisitor() {
	fmt.Println("\n=============== 计算机组件访问�?================")

	// 创建计算机组�?	cpu := &CPU{name: "Intel i7-11700K", cores: 8}
	memory := &Memory{name: "Corsair Vengeance", size: 16 * 1024 * 1024 * 1024}      // 16GB
	hardDrive := &HardDrive{name: "Samsung 970 EVO", size: 500 * 1024 * 1024 * 1024} // 500GB

	// 创建计算�?	computer := &Computer{}
	computer.AddComponent(cpu)
	computer.AddComponent(memory)
	computer.AddComponent(hardDrive)

	// 性能评估
	evaluator := &PerformanceEvaluator{}
	computer.Accept(evaluator)

	// 兼容性检�?	checker := &CompatibilityChecker{}
	computer.Accept(checker)
}

// 颜色标记器访问�?type ColorTagger struct {
	ColorMap map[string]string
}

func (c *ColorTagger) VisitFile(file *File) {
	if file.size > 1024*1024 {
		c.ColorMap[file.GetName()] = "红色 (大文�?"
	} else {
		c.ColorMap[file.GetName()] = "绿色 (小文�?"
	}
}

func (c *ColorTagger) VisitDirectory(dir *Directory) {
	c.ColorMap[dir.GetName()] = "蓝色 (目录)"
}

// 演示访问者模式的优点
func demonstrateVisitorAdvantages() {
	fmt.Println("\n=============== 访问者模式的优点 ================")

	// 1. 增加新的操作很容�?	fmt.Println("1. 增加新的操作很容�?- 只需增加一个新的访问�?")

	// 演示新的操作
	file := &File{name: "large_video.mp4", size: 100 * 1024 * 1024} // 100MB
	dir := &Directory{name: "MyFolder"}

	colorTagger := &ColorTagger{ColorMap: make(map[string]string)}
	file.Accept(colorTagger)
	dir.Accept(colorTagger)

	fmt.Println("文件颜色标记:")
	for name, color := range colorTagger.ColorMap {
		fmt.Printf("  %s: %s\n", name, color)
	}

	// 2. 将相关的操作集中在一�?	fmt.Println("\n2. 将相关的操作集中在一�?- 访问者类包含相关的操作逻辑:")

	// 3. 可以积累状�?	fmt.Println("3. 可以积累状�?- 访问者可以在遍历过程中积累状�?")

	// 4. 可以忽略安全限制
	fmt.Println("4. 可以忽略安全限制 - 访问者可以直接访问对象的内部状�?")

	// 演示积累状�?	fmt.Println("\n演示状态积�?")
	areaCalc := &AreaCalculator{}
	rect := &Rectangle{width: 5, height: 3}
	rect.Accept(areaCalc)
	fmt.Printf("累计面积: %.2f\n", areaCalc.TotalArea)
}

// 主函�?func main() {
	demonstrateWithoutVisitor()
	demonstrateWithVisitor()
	demonstrateComputerVisitor()
	demonstrateVisitorAdvantages()
}

