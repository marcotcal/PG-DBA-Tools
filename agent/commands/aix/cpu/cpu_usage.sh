#!/usr/bin/ksh

# O vmstat 1 2 recolhe 2 amostras com 1 segundo de intervalo.
# A opção -w (wide) garante que as colunas não fiquem coladas em sistemas com muita carga.
# Filtramos a última linha e somamos as colunas us (user) e sy (system).

cpu_uso=$(vmstat -w 1 2 | tail -n 1 | awk '{print $14 + $15}')

echo "CPU Usage (last second): ${cpu_uso}%"