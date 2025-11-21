# Multi-Functional CLI Program in Go

Este programa de linha de comando, desenvolvido em Go, fornece várias funcionalidades que o usuário pode escolher em um menu interativo.

## Índice

- [Visão Geral](#visão-geral)
- [Menu Principal](#menu-principal)
- [Funcionalidades](#funcionalidades)
  - [1. Calculadora](#1-calculadora)
  - [2. Tabuada](#2-tabuada)
  - [3. Paridade](#3-paridade)
  - [4. Fatorial](#4-fatorial)
  - [5. FizzBuzz](#5-fizzbuzz)
  - [6. Contador de Palavras](#6-contador-de-palavras)
  - [7. Validador de E-mail](#7-validador-de-e-mail)
- [Estruturas e Funções](#estruturas-e-funções)
- [Como Usar](#como-usar)

---

## Visão Geral

O programa é composto de diversas funcionalidades básicas. Ele utiliza um menu principal para que o usuário selecione a função desejada. As opções vão desde operações matemáticas simples, até validação de e-mail.

---

## Menu Principal

O menu principal está localizado na função `main()` e oferece as seguintes opções:

```plaintext
Programs
	 (0) Exit
	 (1) Calculator
	 (2) Table
	 (3) Parity
	 (4) Factorial
	 (5) FizzBuzz
	 (6) Word Counter
	 (7) E-mail validator
```

O usuário deve digitar o número da opção desejada. Cada opção executa uma função específica.

---

## Funcionalidades

### 1. Calculadora

Chame pelo menu: (1) Calculator

Oferece as operações de soma, subtração, multiplicação e divisão entre dois números inteiros inseridos pelo usuário.

- **Funções de suporte:**  
  `calculator()`, `inputHandler()`, `sum()`, `subtraction()`, `multiplication()`, `division()`
- **Tratamento de erro:**  
  Conversão de entradas para inteiro e divisão por zero.

---

### 2. Tabuada

Chame pelo menu: (2) Table

Recebe um número e imprime no console a tabuada deste número, de 1 até 10.

- **Função:**  
  `table()`

---

### 3. Paridade

Chame pelo menu: (3) Parity

Recebe um número e informa se ele é par ou ímpar.

- **Função:**  
  `parity()`

---

### 4. Fatorial

Chame pelo menu: (4) Factorial

Recebe um número e retorna seu fatorial.

- **Função:**  
  `factorial()`

---

### 5. FizzBuzz

Chame pelo menu: (5) FizzBuzz

Executa o clássico exercício FizzBuzz até o número 100:  
- Se o número é múltiplo de 3 e 5: imprime "FizzBuzz"
- Se múltiplo apenas de 3: imprime "Fizz"
- Se múltiplo apenas de 5: imprime "Buzz"

- **Função:**  
  `fizzBuzz()`

---

### 6. Contador de Palavras

Chame pelo menu: (6) Word Counter

Recebe uma sentença e retorna a contagem de cada palavra (case-insensitive).

- **Função:**  
  `wordCounter()`

---

### 7. Validador de E-mail

Chame pelo menu: (7) E-mail validator

Solicita nome e e-mail do usuário, validando ambos, usando a estrutura `Person`. O e-mail é validado utilizando a biblioteca padrão `net/mail`.

- **Funções:**  
  `structValidator()`, `isValidEmail()`
- **Struct:**  
  `Person`

---

## Estruturas e Funções

### Structs

```go
type Person struct {
	Name  string
	Email string
}
```

### Funções principais

- `main()`: Menu principal e loop de execução
- `calculator()`: Menu e lógica das operações matemáticas
- `table()`: Tabuada de um número
- `parity()`: Verificação de paridade
- `factorial()`: Cálculo de fatorial
- `fizzBuzz()`: Exercício FizzBuzz clássico
- `wordCounter()`: Contagem de palavras em uma sentença
- `structValidator()`: Validação de nome e e-mail
- `isValidEmail(email *string)`: Validação do formato de e-mail
- Funções auxiliares matemáticas:  
  `sum()`, `subtraction()`, `multiplication()`, `division()`, `inputHandler()`

---

## Como Usar

1. Compile o programa:
   ```sh
   go build -o programa
   ```
2. Execute:
   ```sh
   ./programa
   ```
3. Selecione a opção desejada digitando o número correspondente e siga as instruções na tela.

---