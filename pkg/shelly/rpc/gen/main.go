package main

import (
	"fmt"
	"log"

	. "github.com/dave/jennifer/jen" //nolint:staticcheck
)

func Generic(items ...*Statement) *Statement {
	stmt := Op("[")

	for k, itm := range items {
		if k > 0 {
			stmt = stmt.Op(",")
		}
		stmt = stmt.Add(itm)
	}
	return stmt.Op("]")
}

func RpcType(domain, method, kind string) string {
	return fmt.Sprintf("%s%s%s", domain, method, kind)
}

func main() {

	// const rpcPkg = "github.com/obfu5c8/terraform-provider-shelly/pkg/shelly/rpc"
	const typesPkg = "github.com/obfu5c8/terraform-provider-shelly/pkg/shelly/rpc/types"

	for _, domain := range Domains {

		domainFilename := fmt.Sprintf("./domain_%s.gen.go", domain.Name)
		domainStructName := fmt.Sprintf("%sDomain", domain.Name)

		f := NewFilePathName(fmt.Sprintf("domain_%s", domain.Name), "rpc")

		f.PackageComment("This file was auto-generated. Do not edit")

		f.ImportName(typesPkg, "types")

		f.Func().Id(fmt.Sprintf("New%s", domainStructName)).
			Params(
				Id("client").Id("Client"),
			).
			Id(domainStructName).
			Block(
				Return(
					Id(domainStructName).Values(
						Id("client").Op(":").Id("client"),
					),
				),
			)

		f.Type().Id(domainStructName).Struct(
			Id("client").Id("Client"),
		)

		f.Line()

		for _, method := range domain.Methods {

			paramType := RpcType(domain.Name, method.Name, "Params")

			resultType := RpcType(domain.Name, method.Name, "Result")
			var funcParams = make([]Code, 0, 1)

			var invokeGenerics *Statement = nil
			if method.NoParams {
				invokeGenerics = Generic(Any())
			}

			var paramsPass = Nil()
			if !method.NoParams {
				funcParams = append(funcParams, Id("params").Qual(typesPkg, paramType))
				paramsPass = Id("params")
			}

			f.Comment(method.Comment)
			f.Func().
				Params(
					Id("d").Id(domainStructName),
				).
				Id(method.Name).
				Params(
					funcParams...,
				).
				Params(
					Id("out").Qual(typesPkg, resultType),
					Id("err").Id("error"),
				).
				Block(
					Id("err").Op("=").Id("InvokeMethod").
						Add(invokeGenerics).
						Call(
							Id("d.client"),
							Lit(fmt.Sprintf("%s.%s", domain.Name, method.Name)),
							paramsPass,
							Id("&out"),
						),
					Return(),
				)
		}

		if err := f.Save(domainFilename); err != nil {
			log.Fatal(err)
		}

	}

}
