// Multiplicação de matrizes com MPI (gompi): divisão por blocos de linhas de A.
//
// Uso: mpirun -np P ./paralelo [-n 5000]
package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"

	mpi "github.com/mvneves/gompi"
)

// Semente fixa: as duas versões geram as mesmas matrizes.
const semente = 42

const (
	tagA = 1
	tagB = 2
	tagC = 3
)

func main() {
	n := flag.Int("n", 5000, "dimensão das matrizes")
	flag.Parse()
	N := *n

	mpi.Init()
	defer mpi.Finalize()
	world := mpi.NewComm(true)
	rank, size := world.GetRank(), world.GetSize()
	host, _ := os.Hostname()

	// Blocos de linhas: os "resto" primeiros ranks recebem uma linha a mais.
	base, resto := N/size, N%size
	linhas := make([]int, size)
	inicio := make([]int, size)
	off := 0
	for r := 0; r < size; r++ {
		linhas[r] = base
		if r < resto {
			linhas[r]++
		}
		inicio[r] = off
		off += linhas[r]
	}

	world.Barrier()
	t0 := mpi.WTime()

	var A, B, C, blocoA, blocoC []float64
	var tGeracao, tDistribuicao, tColeta float64
	meu := linhas[rank]

	if rank == 0 {
		A, B = geraMatrizes(N)
		tGeracao = mpi.WTime() - t0

		tD := mpi.WTime()
		for r := 1; r < size; r++ {
			world.Send(A[inicio[r]*N:(inicio[r]+linhas[r])*N], r, tagA)
			world.Send(B, r, tagB)
		}
		tDistribuicao = mpi.WTime() - tD
		blocoA = A[:meu*N]
	} else {
		blocoA = make([]float64, meu*N)
		B = make([]float64, N*N)
		world.Recv(blocoA, 0, tagA)
		world.Recv(B, 0, tagB)
	}

	blocoC = make([]float64, meu*N)
	tC := mpi.WTime()
	multiplica(blocoA, B, blocoC, N)
	tCalc := mpi.WTime() - tC

	var tTotal float64
	if rank == 0 {
		tCol := mpi.WTime()
		C = make([]float64, N*N)
		for r := 1; r < size; r++ {
			world.Recv(C[inicio[r]*N:(inicio[r]+linhas[r])*N], r, tagC)
		}
		copy(C[:meu*N], blocoC)
		tColeta = mpi.WTime() - tCol
		tTotal = mpi.WTime() - t0
	} else {
		world.Send(blocoC, 0, tagC)
	}

	// Impressão somente depois de todas as medições.
	if rank == 0 {
		fmt.Printf("Paralelo: N=%d, P=%d, host0=%s\n", N, size, host)
		fmt.Printf("Tempo de geração:       %.3f s\n", tGeracao)
		fmt.Printf("Tempo de distribuição:  %.3f s\n", tDistribuicao)
		fmt.Printf("Tempo de cálculo (rank 0): %.3f s\n", tCalc)
		fmt.Printf("Tempo de coleta:        %.3f s\n", tColeta)
		fmt.Printf("Tempo total:            %.3f s\n", tTotal)
	}
	world.Barrier()
	fmt.Printf("CALC rank=%d host=%s t=%.3f\n", rank, host, tCalc)
	world.Barrier()
	if rank == 0 {
		verifica(C, N)
	}
}

// geraMatrizes devolve as matrizes A e B, de dimensão n×n, guardadas em
// slices unidimensionais linha a linha: o elemento [i][j] fica na posição i*n + j.
func geraMatrizes(n int) (A, B []float64) {
	rng := rand.New(rand.NewSource(semente))
	A = make([]float64, n*n)
	B = make([]float64, n*n)
	for i := range A {
		A[i] = rng.Float64()
	}
	for i := range B {
		B[i] = rng.Float64()
	}
	return A, B
}

// multiplica calcula C = A × B para um bloco de linhas de A.
// A e C têm o mesmo número de linhas (len(A)/n); B é a matriz n×n inteira.
//
// Os laços estão na ordem i-k-j: o laço interno percorre uma linha de B e
// uma linha de C, posições contíguas na memória, o que aproveita a cache.
func multiplica(A, B, C []float64, n int) {
	linhas := len(A) / n
	for i := 0; i < linhas; i++ {
		ci := C[i*n : (i+1)*n]
		for j := range ci {
			ci[j] = 0
		}
		for k := 0; k < n; k++ {
			a := A[i*n+k]
			bk := B[k*n : (k+1)*n]
			for j := range ci {
				ci[j] += a * bk[j]
			}
		}
	}
}

// verifica imprime os quatro cantos de C e a soma de todos os elementos.
// A saída deve ser idêntica nas versões sequencial e paralela.
func verifica(C []float64, n int) {
	fmt.Println("Verificação:")
	fmt.Printf("  C[0][0]     = %.15f\n", C[0])
	fmt.Printf("  C[0][N-1]   = %.15f\n", C[n-1])
	fmt.Printf("  C[N-1][0]   = %.15f\n", C[(n-1)*n])
	fmt.Printf("  C[N-1][N-1] = %.15f\n", C[(n-1)*n+n-1])
	soma := 0.0
	for _, v := range C {
		soma += v
	}
	fmt.Printf("  Checksum    = %.15f\n", soma)
}
