#!/bin/sh
# From a painted sheet to a light model with a skeleton: modelar.sh short-name sheet-id (for example: pfc feiticeira-casca).
# Look at the sheet first: from here on every step costs credits (50 the model, 25 the skeleton).
set -e; cd "$(dirname "$0")/.."; A=$1; I=$2; T=../prototipo3d/ferramentas/tripo.sh; PY=${PY:-python3}; B=/Applications/Blender.app/Contents/MacOS/Blender
$PY ferramentas/cortar.py "$I"; for v in frente esquerda costas direita; do cp "raw/$I-$v.png" "raw/$A-$v.png"; done
sh $T envia raw/$A-frente.png raw/$A-esquerda.png raw/$A-costas.png raw/$A-direita.png
sh $T faz ${A}_v35 /generation/multiview-to-model "{\"inputs\":[{\"front\":\"#$A-frente.png\"},{\"left\":\"#$A-esquerda.png\"},{\"back\":\"#$A-costas.png\"},{\"right\":\"#$A-direita.png\"}],\"model\":\"v3.5-20261108\",\"texture\":true,\"pbr\":false,\"texture_quality\":\"detailed\",\"delight\":true}"
sh $T espera ${A}_v35 | cut -c1-160
sh $T faz ${A}_rig /animations/rig "{\"input\":\"@${A}_v35\",\"model\":\"v3.0-20260909\",\"rig_type\":\"biped\",\"spec\":\"mixamo\",\"out_format\":\"glb\"}"
sh $T espera ${A}_rig | cut -c1-160
$B -b --factory-startup -P ferramentas/reduzir.py -- ../prototipo3d/raw/${A}_rig.glb raw/$A.glb 16000 2048 sombra.75 2>&1 | grep "^OK\|rror" | cut -c1-140
