# Conversor de Temperatura em Go

Este é um pequeno projeto desenvolvido para praticar e compreender os fundamentos da linguagem **Go (Golang)**.

O programa converte a temperatura de ebulição da água de **Fahrenheit para Celsius**, utilizando a fórmula:

```text
°C = (°F - 32) × 5 / 9
```

Considerando a temperatura de ebulição da água como `212 °F`, o resultado da conversão é `100 °C`.

## Objetivo do projeto

Este projeto foi criado durante os estudos na plataforma [DIO.me](https://www.dio.me/), acompanhando as aulas ministradas pela instrutora **Tenille**.

Seu objetivo é colocar em prática conceitos básicos da linguagem Go, como:

- declaração do pacote `main`;
- importação de pacotes;
- uso do pacote `fmt`;
- criação de constantes e variáveis;
- utilização do tipo `float64`;
- inferência de tipos;
- operações aritméticas;
- criação da função `main`;
- exibição de informações no terminal.

## Código principal

```go
package main

import "fmt"

const ebulicaoF float64 = 212.0

func main() {
	var tempF = ebulicaoF
	var tempC = (tempF - 32) * 5 / 9

	fmt.Println("A temperatura de ebulição da água em °F:", tempF)
	fmt.Println("A temperatura de ebulição da água em °C:", tempC)
}
```

## Como executar

### Pré-requisito

É necessário ter o [Go](https://go.dev/dl/) instalado no computador.

### Execução

Clone este repositório e acesse a pasta do projeto:

```bash
git clone URL_DO_REPOSITORIO
cd NOME_DO_REPOSITORIO
```

Execute o programa:

```bash
go run temp.go
```

Saída esperada:

```text
A temperatura de ebulição da água em °F: 212
A temperatura de ebulição da água em °C: 100
```

## Tecnologias utilizadas

- Go
- Git
- GitHub

## Aprendizados

Com este exercício, foi possível compreender a estrutura básica de um programa em Go, trabalhar com valores numéricos e aplicar uma fórmula matemática para realizar a conversão de temperatura.

## Créditos

Projeto desenvolvido para fins educacionais durante um curso da plataforma **DIO.me**, com aulas da instrutora **Tenille**.
