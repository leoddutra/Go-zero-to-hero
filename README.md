## **1. Concorrência e Assincronismo**

### **Node.js**

- Para criar funções assíncronas:
    - Usamos `async` e `await` ou `then`.
- Exemplo:

```jsx
async function buscarDados() {
  const dados = await fetch('https://api.exemplo.com');
  console.log(await dados.json());
}

```

---

### **Go**

- Não existe `async/await`.
- Concorrência é feita com **goroutines** usando a palavra-chave `go`.
- Exemplo:

```go
package main

import (
	"fmt"
	"time"
)

func tarefa() {
	fmt.Println("Executando tarefa...")
}

func main() {
	go tarefa() // executa em paralelo
	time.Sleep(1 * time.Second) // aguarda a goroutine terminar
}

```

📌 **Resumo:**

- **Node.js** → Assíncrono com `async/await`.
- **Go** → Concorrência com goroutines.

---

## **2. Performance e Memória**

- **Go**:
    - Compilado para binário → rápido, leve e sem interpretador.
    - Menor consumo de memória, ideal para redes e alta carga.

O compilador Go faz três passos:

Quando você compila um programa em Go, ele vira um **binário único** — ou seja, um arquivo executável que já contém **todo o código, bibliotecas e dependências necessárias** para rodar.

Não precisa de Node, Python, Java ou nenhum runtime instalado na máquina do usuário.

Isso traz várias vantagens:

- 🚀 **Desempenho alto** → não há interpretador no meio do caminho.
- 📦 **Portabilidade** → é só compilar para outro sistema operacional/arquitetura.
- 🔒 **Menos dependências** → reduz risco de erros por falta de pacotes no ambiente.
- 📉 **Baixo consumo de memória** → ideal para aplicações escaláveis e com muitas conexões.

Quando executa:

```bash

go build main.go

```

O compilador Go faz três passos:

1. **Parsing (Análise do código)**
    - Lê seu código e verifica a sintaxe.
    - Se algo estiver errado (ex.: esquecer `}`), ele para e mostra o erro.
2. **Compilação para linguagem de máquina**
    - Traduz seu código para **instruções de baixo nível** que o processador entende.
    - Diferente de linguagens interpretadas (Node.js, Python), não precisa rodar num interpretador.
3. **Linkagem estática**
    - Junta **seu código + bibliotecas padrão do Go** em **um único arquivo binário**.
    - É **linkagem estática**, ou seja, não depende de arquivos externos na hora de rodar.

- **Node.js**:
    - Interpretado → mais flexível, mas geralmente mais lento.
    - Consome mais memória em aplicações grandes.

---

## **3. Portabilidade**

- Go compila para diferentes **sistemas operacionais** e **arquiteturas**.
- O binário é específico para cada sistema (Windows, Linux, etc.).
- Compilação cruzada:

```bash
# Compilar para Windows (64 bits)
GOOS=windows GOARCH=amd64 go build

# Compilar para Linux (64 bits)
GOOS=linux GOARCH=amd64 go build

```

- Binários Linux funcionam na maioria das distros (Ubuntu, Fedora, Arch...) desde que a arquitetura seja compatível.

---

## **4. Documentação no Terminal**

- Comando antigo:

```bash
godoc fmt

```

- Comando atual:

```bash
go doc fmt

```

- Mostra a documentação do pacote diretamente no terminal.

---

## **5. Tipos em Go**

### **Inteiros**

- **Sem sinal (apenas positivos)**: `uint8`, `uint16`, `uint32`, `uint64`
- **Com sinal (positivos e negativos)**: `int8`, `int16`, `int32`, `int64`
- **Aliases úteis**:
    - `uint8` → `byte`
    - `int32` → `rune` (caractere Unicode)

Exemplo:

```go
var a int = -10
var b uint = 20
fmt.Println(a, b)

```

---

### **Ponto Flutuante**

- `float32` → menor precisão
- `float64` → mais precisão (**mais comum**)

```go
var pi float64 = 3.14159
fmt.Println(pi)

```

---

### **Strings**

- Sequência de caracteres com tamanho fixo.
- Declaradas com `""` ou `''`.
- Funções úteis:
    - `len(s)` → tamanho
    - `s[2]` → caractere específico
    - `"A" + "B"` → concatenação

---

### **Booleanos**

- Verdadeiro ou falso (`true` / `false`)
- Operadores:
    - `&&` → E lógico
    - `||` → OU lógico
    - `!` → negação

---

### **Inferência de Tipos**

- Go identifica o tipo automaticamente com `:=`

```go
x := 10       // int
y := 3.14     // float64
nome := "Leo" // string

```

📌 Vantagem: código mais limpo e menos verboso.

---

## **6. Comparação Rápida: Go vs Node.js**

| Característica | Go | Node.js |
| --- | --- | --- |
| Execução | Compilado | Interpretado |
| Assincronismo | Goroutines | async/await |
| Memória | Menor uso | Maior uso |
| Portabilidade | Binário por SO | Depende do Node instalado |
| Velocidade | Alta | Média |
| Escalabilidade | Excelente para concorrência | Boa, mas limitada ao event loop |

DIA 2.

## **1️⃣ Palavras reservadas**

- São palavras já definidas pela linguagem Go.
- **Não podem ser usadas** para criar variáveis, funções ou identificadores com esse nome.
- Go herdou esse conceito da linguagem C.
- Possui **25 palavras reservadas**.

📦 **Tabela das 25 palavras reservadas:**

```
break      default      func     interface   select
case       defer        go       map         struct
chan       else         goto     package     switch
const      fallthrough  if       range       type
continue   for          import   return      var

```

📌 **Exemplo errado (tenta usar palavra reservada como variável):**

```go
package main

func main() {
    var for int // ERRO: "for" é palavra reservada
}

```

📌 **Exemplo certo:**

```go
package main

func main() {
    const PI = 3.14 // "const" é palavra reservada para constantes
}

```

---

## **2️⃣ Expressões e comandos**

- São instruções escritas no código para o programa executar uma ação.
- Podem ser:
    - **Repetição**: `for`
    - **Atribuição**: `:=`
    - **Declaração**: `var`
    - **Condicional**: `if`, `switch`

📌 **Exemplo:**

```go
package main

import "fmt"

func main() {
    // Declaração
    var x int = 5

    // Atribuição
    x = 10

    // Condicional
    if x > 5 {
        fmt.Println("Maior que 5")
    }

    // Repetição
    for i := 0; i < 3; i++ {
        fmt.Println("Loop número:", i)
    }
}

```

---

## **3️⃣ Variáveis**

- **Área de armazenagem** para um valor de um **tipo específico**.
- Possui um **nome associado** para ser usada no código.

📌 **Exemplo:**

```go
package main

import "fmt"

func main() {
    var nome string = "Leo"
    var idade int = 25
    fmt.Printf("Nome: %s, Idade: %d\n", nome, idade)
}

```

## **🔹 Bloco**

É tudo que está **entre chaves `{}`** no Go.

Exemplos de blocos:

```go
if x > 0 { ... }
for i := 0; i < 5; i++ { ... }
func main() { ... }

```

📌 Cada bloco **pode ter suas próprias variáveis** que só funcionam ali dentro.

---

## **🔹 Escopo**

É **onde uma variável pode ser acessada** no código.

Existem dois principais escopos em Go:

### **1. Variáveis de pacote (escopo global no pacote)**

- Declaradas **fora** de qualquer função.
- Valem para **todo o pacote**.
- Pode ser usada **em qualquer função** dentro do mesmo `package`.

```go
package main

import "fmt"

// Variável de pacote
var nome = "Leo"

func main() {
    fmt.Println(nome) // Funciona
}

func outraFunc() {
    fmt.Println(nome) // Também funciona
}

```

---

### **2. Variáveis locais (escopo de função ou bloco)**

- Criadas **dentro de uma função** ou dentro de `{}`.
- Só funcionam **dentro desse bloco**.
- Fora dele, dão erro.

```go
package main

import "fmt"

func main() {
    var idade = 25
    fmt.Println(idade) // Funciona

    {
        var cidade = "São Paulo"
        fmt.Println(cidade) // Funciona
    }

    // fmt.Println(cidade) // ❌ Erro: cidade não existe aqui
}

```

---

💡 **Resumo rápido**

- ✅ Pode declarar variável **acima do `main()`** → escopo global no pacote.
- ✅ Pode declarar variável **dentro do `main()`** → escopo local.
- ❌ Não pode acessar variável local **fora do bloco** onde ela foi criada.

**1. Abstração**

- **O que é:** Esconder os detalhes de como algo funciona, mostrando só o necessário para usar.
- **Exemplo:** Você usa `fmt.Println("Oi")` sem saber como o Go escreve na tela.

```go
package main
import "fmt"

func main() {
    fmt.Println("Oi") // abstração: não vemos como o print funciona internamente
}

```

---

### **2. Parâmetros**

- **O que é:** Valores que passamos para uma função, para que ela use durante a execução.
- **Exemplo:**

```go
package main
import "fmt"

func soma(a int, b int) {
    fmt.Println(a + b)
}

func main() {
    soma(3, 5) // a=3, b=5 → imprime 8
}

```

---

### **3. Objetos e Classes no Go**

- Go não tem classes/objetos como Java ou Python.
- Usa **struct** (guarda dados) + **funções** (dão comportamento).
- **Exemplo:**

```go
package main
import "fmt"

type Pessoa struct {
    nome string
    idade int
}

// Função que age como "método"
func (p Pessoa) apresentar() {
    fmt.Println("Oi, eu sou", p.nome)
}

func main() {
    p1 := Pessoa{nome: "Leo", idade: 25}
    p1.apresentar()
}

```

---

### **4. Estrutura**

- **O que é:** Uma `struct` que guarda **estados/dados**, mas **não tem comportamento** sozinha.
- **Exemplo:**

```go
type Carro struct {
    marca string
    ano   int
}

```

Aqui, `Carro` só guarda informações.

Para ter comportamento, precisaríamos criar funções associadas.

### Pontos importantes:

- **`type Pessoa struct { ... }`** → Cria um novo tipo chamado `Pessoa` com campos (`nome`, `idade`).
- **Métodos** → São funções associadas a um tipo (`func (p Pessoa) ...`).
- **Receiver por valor** → `(p Pessoa)` cria uma cópia da struct.
- **Receiver por ponteiro** → `(p *Pessoa)` permite alterar o valor original da struct.
- **Instanciação** → Pode ser feita de várias formas:
    - `Pessoa{nome: "Leo", idade: 25}`
    - `var p Pessoa` e depois preencher.
    - `new(Pessoa)` retorna ponteiro.

### 🧠 **1. Sistemas de Tipos (Types)**

Um **sistema de tipos** é um conjunto de regras que define **que tipos de valores** (como número, texto, booleano, etc.) podem ser usados em variáveis, funções, expressões, etc.

**Go é uma linguagem fortemente tipada**, ou seja, **você precisa respeitar os tipos**.

Exemplos:

```go
var idade int = 25        // inteiro
var nome string = "Leo"   // texto
var ativo bool = true     // booleano

```

Também tem **inferência de tipo**:

```go
altura := 1.75 // Go entende que é float64

```

---

### 🧩 **2. Interfaces**

Interfaces **definem comportamentos esperados** de um tipo.

Se um tipo implementa todos os métodos da interface, ele "satisfaz" aquela interface automaticamente (sem precisar declarar isso).

**Exemplo:**

```go
type Animal interface {
    Falar() string
}

type Cachorro struct{}

func (c Cachorro) Falar() string {
    return "Au au!"
}

func emitirSom(a Animal) {
    fmt.Println(a.Falar())
}

func main() {
    var dog Cachorro
    emitirSom(dog) // Saída: Au au!
}

```

💡 Go usa interfaces para garantir **flexibilidade** e **abstração**.

---

### ⚠️ **3. Exceções**

- **Go NÃO possui exceções (try/catch)** como JavaScript ou Python.
- Em vez disso, Go trabalha com **tratamento explícito de erros** usando o valor `error`.

**Exemplo:**

```go
import "errors"

func dividir(a, b int) (int, error) {
    if b == 0 {
        return 0, errors.New("divisão por zero")
    }
    return a / b, nil
}

func main() {
    resultado, err := dividir(10, 0)
    if err != nil {
        fmt.Println("Erro:", err)
        return
    }
    fmt.Println("Resultado:", resultado)
}

```

---

### 🔒 **4. Constantes (const)**

`const` define valores **fixos**, que não podem ser alterados depois de definidos.

**Exemplo:**

```go
const PI = 3.14159
const mensagem = "Bem-vindo"

```

---

### ⚡ **5. Operador Curto de Atribuição (`:=`)**

Usado **dentro de blocos de código (como em funções)** para **declarar e atribuir valor a uma variável ao mesmo tempo**, com inferência de tipo.

**Exemplo:**

```go
func main() {
    idade := 30        // tipo inferido: int
    nome := "Leonardo" // tipo inferido: string
    fmt.Println(idade, nome)
}

```

🚫 Fora de blocos (`func`), você **não pode** usar `:=`, deve usar `var` ou `const`.

---

## 📌 Resumo Visual

| Conceito | O que é |
| --- | --- |
| **Sistema de tipos** | Regras que definem os tipos permitidos no código (int, string, bool…) |
| **Interface** | Define comportamentos esperados para um tipo |
| **Exceções** | Go não usa try/catch, usa `error` como retorno |
| **Constante** (`const`) | Valor fixo que não muda |
| **Operador curto** (`:=`) | Declara e atribui tipo automaticamente dentro de funções |

