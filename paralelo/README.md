# T2: versão paralela (MPI em Go)

Compilar no frontend, com o OpenMPI do cluster:

```bash
export PKG_CONFIG_PATH=/LADAPPs/OpenMPI/openmpi-4.1.1/lib/pkgconfig
go mod tidy && go build -o paralelo .
```

Executar (teste rápido, em `salloc`): `mpirun -np 4 ./paralelo -n 503`
Medições: `sbatch jobs/p-1x8.job` (da raiz do repositório).
