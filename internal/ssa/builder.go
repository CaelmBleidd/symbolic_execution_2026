// Package ssa предоставляет функции для построения SSA представления
package ssa

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"sort"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"
)

// Builder отвечает за построение SSA из исходного кода Go
type Builder struct {
	fset *token.FileSet
}

// NewBuilder создаёт новый экземпляр Builder
func NewBuilder() *Builder {
	return &Builder{
		fset: token.NewFileSet(),
	}
}

// TODO: Реализуйте следующие методы в рамках домашнего задания

// ParseAndBuildSSA парсит исходный код Go и создаёт SSA представление
// Возвращает SSA программу и функцию по имени
func (b *Builder) ParseAndBuildSSA(source string, funcName string) (*ssa.Function, error) {
	// TODO: Реализовать
	// Шаги:
	file, err := parser.ParseFile(b.fset, "virt-file.go", source, 0)

	if err != nil {
		return nil, err
	}

	pkg := types.NewPackage("input", file.Name.Name)

	conf := &types.Config{
		Importer: importer.Default(),
		Sizes:    types.SizesFor("gc", "amd64"),
	}
	// 2. Создание SSA программы
	ssaPkg, _, err := ssautil.BuildPackage(conf, b.fset, pkg, []*ast.File{file}, ssa.InstantiateGenerics)

	if err != nil {
		return nil, err
	}

	// 3. Поиск нужной функции по имени
	ssaFunc := ssaPkg.Func(funcName)

	if ssaFunc == nil {
		return nil, fmt.Errorf("Failed to find funcName: %s", funcName)
	}

	return ssaFunc, nil
}

func (b *Builder) LoadPackage(dir string) (*ssa.Package, error) {
	config := &packages.Config{
		Mode: packages.LoadAllSyntax,
		Dir:  dir,
		Fset: b.fset,
	}

	pkgs, err := packages.Load(config, ".")

	if err != nil {
		return nil, err
	}

	if len(pkgs) != 1 {
		return nil, fmt.Errorf(
			"expected one package, got %d",
			len(pkgs),
		)
	}

	if packages.PrintErrors(pkgs) > 0 {
		return nil, fmt.Errorf("failed to load package %s", dir)
	}

	program, ssaPackages := ssautil.Packages(
		pkgs,
		ssa.InstantiateGenerics,
	)

	if ssaPackages[0] == nil {
		return nil, fmt.Errorf("failed to build SSA package")
	}

	program.Build()

	return ssaPackages[0], nil
}

func PackageFunctions(pkg *ssa.Package) []*ssa.Function {
	var functions []*ssa.Function

	for _, member := range pkg.Members {
		fn, ok := member.(*ssa.Function)

		if !ok {
			continue
		}

		if fn.Synthetic != "" || len(fn.Blocks) == 0 {
			continue
		}

		functions = append(functions, fn)
	}

	sort.Slice(functions, func(i, j int) bool {
		return functions[i].Name() < functions[j].Name()
	})

	return functions
}
