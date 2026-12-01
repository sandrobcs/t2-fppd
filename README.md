# T2 FPPD: Multiplicação de matrizes com MPI em Go

Todos os comandos abaixo partem da **raiz deste repositório**, no frontend do Atlântica.

## 1. Preparação

```bash
cd ..
git clone https://github.com/mvneves/lad-go-mpi.git      # ao lado deste repositório
cd lad-go-mpi && source setup.sh && make && cd ../<este-repositorio>
```

## 2. Compilar (no frontend; nunca medir lá)

```bash
export PKG_CONFIG_PATH=/LADAPPs/OpenMPI/openmpi-4.1.1/lib/pkgconfig
(cd paralelo && go mod tidy && go build -o paralelo .)
(cd sequencial && go build -o sequencial .)
```

## 3. Validar a correção (N pequeno, só para validar)

```bash
salloc -N 1 -n 4
mpirun -np 4 ./paralelo/paralelo -n 503     # 503 não é divisível por 2, 4, 8...
./sequencial/sequencial -n 503
exit
```

A seção "Verificação" (cantos e checksum) deve ser idêntica nas duas saídas.

## 4. Submeter os jobs

Limite de **2 jobs na fila por usuário**: submeta 2, espere terminarem, submeta os próximos. Ordem:

`hello`, `sequencial`, `p-1x2`, `p-1x4`, `p-1x6`, `p-1x8`, `p-2x8`, `p-4x8`, `p-2x4`, `p-4x2`, `p-1x16`, `p-1x32`

```bash
sbatch jobs/hello.job
sbatch jobs/sequencial.job
sbatch jobs/p-1x8.job      # exemplo
```

Cada job paralelo roda 10 repetições. Se 1 hora não bastar, aumente `-t` no `.job`.

**Opções de binding:** se o `mpirun` do cluster rejeitar alguma opção (`--map-by`, `--bind-to`, `--oversubscribe`), simplifique para o que funcionar e **anote a mudança aqui**.

Mudanças feitas nos jobs: _(nenhuma até agora)_

## 5. Coletar saídas

Os `.out` aparecem em `saidas/`. **Não editar.** Ao final:

```bash
git add saidas/ && git commit -m "Saídas dos jobs"
```
