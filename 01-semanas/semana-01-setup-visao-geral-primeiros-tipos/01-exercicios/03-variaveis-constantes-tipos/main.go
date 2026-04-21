package main

import "fmt"

func main() {
	// =========================
	// TIPOS BÁSICOS
	// =========================

	nome := "Lucas"      // string
	idade := 25          // int
	altura := 1.73       // float64
	ativo := true        // bool
	letra := 'A'         // rune (apelido de int32)
	x := 42              // int, usado para ponteiro
	var vazio any = nome // any/interface{}, para exemplo genérico

	// =========================
	// %v
	// Imprime o valor no formato padrão
	// Serve para quase qualquer tipo
	// =========================
	fmt.Printf("%%v -> %v\n", nome)
	fmt.Printf("%%v -> %v\n", idade)
	fmt.Printf("%%v -> %v\n", altura)
	fmt.Printf("%%v -> %v\n", ativo)

	// =========================
	// %T
	// Imprime o tipo da variável
	// =========================
	fmt.Printf("%%T -> %T\n", nome)
	fmt.Printf("%%T -> %T\n", idade)
	fmt.Printf("%%T -> %T\n", altura)
	fmt.Printf("%%T -> %T\n", ativo)
	fmt.Printf("%%T -> %T\n", letra)

	// =========================
	// %s
	// Imprime string
	// Use com valores do tipo string
	// =========================
	fmt.Printf("%%s -> %s\n", nome)

	// =========================
	// %q
	// Imprime string ou rune entre aspas
	// Para string: "texto"
	// Para rune: 'A'
	// =========================
	fmt.Printf("%%q -> %q\n", nome)
	fmt.Printf("%%q -> %q\n", letra)

	// =========================
	// %d
	// Imprime inteiro em base decimal
	// Use com int, int8, int16, int32, int64...
	// =========================
	fmt.Printf("%%d -> %d\n", idade)

	// =========================
	// %b
	// Imprime número inteiro em binário
	// =========================
	fmt.Printf("%%b -> %b\n", idade)

	// =========================
	// %o
	// Imprime número inteiro em octal
	// =========================
	fmt.Printf("%%o -> %o\n", idade)

	// =========================
	// %x
	// Imprime número inteiro em hexadecimal minúsculo
	// =========================
	fmt.Printf("%%x -> %x\n", idade)

	// =========================
	// %X
	// Imprime número inteiro em hexadecimal maiúsculo
	// =========================
	fmt.Printf("%%X -> %X\n", idade)

	// =========================
	// %f
	// Imprime float com 6 casas por padrão
	// =========================
	fmt.Printf("%%f -> %f\n", altura)

	// =========================
	// %.2f
	// Imprime float com 2 casas decimais
	// Você pode trocar o 2 por outro número
	// =========================
	fmt.Printf("%%.2f -> %.2f\n", altura)

	// =========================
	// %t
	// Imprime bool: true ou false
	// =========================
	fmt.Printf("%%t -> %t\n", ativo)

	// =========================
	// %c
	// Imprime um rune/int como caractere
	// 'A' vira A
	// =========================
	fmt.Printf("%%c -> %c\n", letra)

	// =========================
	// %U
	// Imprime o valor Unicode de um rune
	// Exemplo: U+0041
	// =========================
	fmt.Printf("%%U -> %U\n", letra)

	// =========================
	// %p
	// Imprime o endereço de memória de um ponteiro
	// Precisa passar um ponteiro, como &x
	// =========================
	fmt.Printf("%%p -> %p\n", &x)

	// =========================
	// %%
	// Imprime o símbolo de porcentagem literal
	// =========================
	fmt.Printf("%% -> 100%% concluído\n")

	// =========================
	// LARGURA DE CAMPO
	// %10s
	// Reserva no mínimo 10 espaços para string
	// Alinha à direita
	// =========================
	fmt.Printf("|%10s|\n", nome)

	// =========================
	// %-10s
	// Reserva no mínimo 10 espaços
	// Alinha à esquerda
	// =========================
	fmt.Printf("|%-10s|\n", nome)

	// =========================
	// %5d
	// Reserva no mínimo 5 espaços para inteiro
	// =========================
	fmt.Printf("|%5d|\n", idade)

	// =========================
	// %8.2f
	// Reserva largura 8 e mostra 2 casas decimais
	// =========================
	fmt.Printf("|%8.2f|\n", altura)

	// =========================
	// EXEMPLOS COM OUTROS TIPOS NUMÉRICOS
	// =========================

	var i8 int8 = 10
	var i16 int16 = 32000
	var i32 int32 = 100000
	var i64 int64 = 999999999
	var u uint = 20
	var u8 uint8 = 255
	var f32 float32 = 3.14

	fmt.Printf("int8   -> valor: %d | tipo: %T\n", i8, i8)
	fmt.Printf("int16  -> valor: %d | tipo: %T\n", i16, i16)
	fmt.Printf("int32  -> valor: %d | tipo: %T\n", i32, i32)
	fmt.Printf("int64  -> valor: %d | tipo: %T\n", i64, i64)
	fmt.Printf("uint   -> valor: %d | tipo: %T\n", u, u)
	fmt.Printf("uint8  -> valor: %d | tipo: %T\n", u8, u8)
	fmt.Printf("float32-> valor: %.2f | tipo: %T\n", f32, f32)

	// =========================
	// EXEMPLOS COM any / interface{}
	// %v funciona muito bem aqui
	// %T mostra o tipo concreto armazenado
	// =========================
	fmt.Printf("any com %%v -> %v\n", vazio)
	fmt.Printf("any com %%T -> %T\n", vazio)

	// =========================
	// RESUMO VISUAL
	// =========================
	fmt.Printf("\n--- RESUMO ---\n")
	fmt.Printf("%%v  = valor genérico\n")
	fmt.Printf("%%T  = tipo\n")
	fmt.Printf("%%s  = string\n")
	fmt.Printf("%%q  = string/rune com aspas\n")
	fmt.Printf("%%d  = inteiro decimal\n")
	fmt.Printf("%%b  = binário\n")
	fmt.Printf("%%o  = octal\n")
	fmt.Printf("%%x  = hexadecimal minúsculo\n")
	fmt.Printf("%%X  = hexadecimal maiúsculo\n")
	fmt.Printf("%%f  = float\n")
	fmt.Printf("%%.2f = float com 2 casas\n")
	fmt.Printf("%%t  = bool\n")
	fmt.Printf("%%c  = caractere\n")
	fmt.Printf("%%U  = unicode\n")
	fmt.Printf("%%p  = ponteiro\n")
	fmt.Printf("%%%% = símbolo %%\n")
}
