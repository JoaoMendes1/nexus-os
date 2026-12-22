"""Gera client/src/corpo/modelo/corpo.bin: o corpo 3D da tela Corpo.

Uso:  python3 -I scripts/corpo/gerar.py <pasta mpfb2> <saida.bin>

A malha e as variações vêm do MakeHuman (MPFB2), em domínio público (CC0 1.0). A pasta mpfb2
é a `anny/data/mpfb2` de dentro do pacote `anny` do PyPI (só os dados são usados):

    pip download anny==0.6.2 --no-deps && unzip anny-*.whl -d anny

O que o script faz, uma vez só, para o navegador não precisar fazer:
  1. monta um corpo adulto masculino neutro e o põe em pé, com os braços soltos;
  2. guarda as variações: mais ou menos músculo, mais ou menos gordura, e o engrossar de cada
     parte medida (uma variação por medida, que só mexe naquela altura do corpo);
  3. acha por onde a fita métrica passa em cada medida (pontos sobre a malha);
  4. tabela o contorno de cada medida e o volume para uma grade de músculo x gordura, que o
     app usa para chutar o corpo antes do ajuste fino.

Só depende de numpy.
"""

import gzip
import json
import struct
import sys
from pathlib import Path

import numpy as np

PASTA, SAIDA = Path(sys.argv[1]), Path(sys.argv[2])
N_CORPO = 13380  # os vértices seguintes do base.obj são roupas-guia e cubos de articulação
DM = 10.0  # o MakeHuman mede em decímetros; o arquivo sai em centímetros
PASSO_BASE = 0.005  # cm por unidade, posições (int16)
PASSO_DELTA = 0.02  # cm por unidade, variações (int16)


# ---------- leitura ----------


def ler_obj():
    verts, quads, grupos, grupo = [], [], {}, None
    for linha in (PASTA / "3dobjs/base.obj").read_text().splitlines():
        p = linha.split()
        if not p:
            continue
        if p[0] == "v":
            verts.append([float(x) for x in p[1:4]])
        elif p[0] == "g":
            grupo = p[1]
        elif p[0] == "f":
            f = [int(x.split("/")[0]) - 1 for x in p[1:]]
            grupos.setdefault(grupo, set()).update(f)
            quads.append((grupo, f))
    return np.array(verts), quads, {g: sorted(v) for g, v in grupos.items()}


def alvo(nome):
    """Um .target do MakeHuman: deslocamento de cada vértice (zero onde não aparece)."""
    d = np.zeros((TOTAL, 3))
    with gzip.open(PASTA / "targets" / f"{nome}.target.gz", "rt") as f:
        for linha in f:
            p = linha.split()
            if len(p) == 4 and not linha.startswith("#"):
                d[int(p[0])] = [float(x) for x in p[1:]]
    return d


BASE, QUADS, GRUPOS = ler_obj()
TOTAL = len(BASE)


def universal(musculo, gordura):
    m = alvo(f"macrodetails/universal-male-young-{musculo}muscle-{gordura}weight")
    p = alvo(f"macrodetails/proportions/male-young-{musculo}muscle-{gordura}weight-idealproportions")
    return m + 0.55 * p


media = universal("average", "average")
forte = universal("max", "average")
racas = sum(alvo(f"macrodetails/{r}-male-young") for r in ("african", "asian", "caucasian")) / 3
# Neutro: um pouco acima da média de músculo, que é de quem treina.
NEUTRO_MUSCULO = 0.42
neutro = BASE + racas + media + NEUTRO_MUSCULO * (forte - media)
macros = {
    "musculo+": (1 - NEUTRO_MUSCULO) * (forte - media),
    "musculo-": universal("min", "average") - media - NEUTRO_MUSCULO * (forte - media),
    "gordura+": universal("average", "max") - media,
    "gordura-": universal("average", "min") - media,
}


def junta(nome):
    return neutro[GRUPOS[f"joint-{nome}"]].mean(0)


# ---------- pose ----------
# Skinning linear: cada vértice segue a média das juntas que o puxam. Como a pose é fixa, a
# transformação de cada vértice também é, e vale para as variações (só a parte que gira).

pesos_rig = json.loads((PASTA / "rigs/standard/weights.default.json").read_text())["weights"]


def rot(eixo, graus):
    e = np.asarray(eixo, float)
    e = e / np.linalg.norm(e)
    a = np.radians(graus)
    k = np.array([[0, -e[2], e[1]], [e[2], 0, -e[0]], [-e[1], e[0], 0]])
    return np.eye(3) + np.sin(a) * k + (1 - np.cos(a)) * k @ k


def osso_do_grupo(nome):
    lado = {"L": "l", "R": "r"}.get(nome.split(".")[-1], "")
    n = nome.split(".")[0]
    if n.startswith("finger"):
        return f"{lado}-{n}"
    for prefixo, osso in (
        ("clavicle", "clavicula"), ("shoulder", "clavicula"), ("upperarm", "braco"), ("lowerarm", "antebraco"),
        ("wrist", "mao"), ("metacarpal", "mao"), ("upperleg", "coxa"), ("lowerleg", "canela"), ("foot", "pe"), ("toe", "pe"),
    ):
        if n.startswith(prefixo):
            return f"{lado}-{osso}"
    if n.startswith("neck"):
        return "pescoco"
    if n.startswith(("spine", "root", "pelvis", "breast")):
        return "torax" if n in ("spine01", "spine02", "breast") else "tronco"
    return "cabeca"


OSSOS = {"tronco": (None, "pelvis"), "torax": ("tronco", "spine-2"), "pescoco": ("torax", "neck"), "cabeca": ("pescoco", "head")}
for l in "lr":
    OSSOS |= {
        f"{l}-clavicula": ("torax", f"{l}-clavicle"), f"{l}-braco": (f"{l}-clavicula", f"{l}-shoulder"),
        f"{l}-antebraco": (f"{l}-braco", f"{l}-elbow"), f"{l}-mao": (f"{l}-antebraco", f"{l}-hand"),
        f"{l}-coxa": ("tronco", f"{l}-upper-leg"), f"{l}-canela": (f"{l}-coxa", f"{l}-knee"), f"{l}-pe": (f"{l}-canela", f"{l}-ankle"),
    }
    for d in range(1, 6):
        for s in range(1, 4):
            OSSOS[f"{l}-finger{d}-{s}"] = (f"{l}-mao" if s == 1 else f"{l}-finger{d}-{s - 1}", f"{l}-finger-{d}-{s}")

PESO = {o: np.zeros(TOTAL) for o in OSSOS}
for grupo, lista in pesos_rig.items():
    o = osso_do_grupo(grupo)
    for i, w in lista:
        PESO[o][i] += w
soma = sum(PESO.values())
soma[soma == 0] = 1
for o in PESO:
    PESO[o] /= soma


GIRO_MAO = 38  # palmas viradas para as coxas


def giros_da_pose(balanco=0.0):
    """Rotação de cada junta. balanco=1 é a outra ponta do movimento parado (peso do corpo
    trocando de perna, cabeça e braços acompanhando)."""
    b = balanco
    g = {}
    for l, s in (("l", 1), ("r", -1)):
        g[f"{l}-clavicula"] = rot([0, 0, 1], -s * 5)
        g[f"{l}-braco"] = rot([1, 0, 0], 2 + 2.0 * b * s) @ rot([0, 0, 1], -s * (24 - 1.2 * b))
        g[f"{l}-antebraco"] = rot([0, 0, 1], -s * 13) @ rot([1, 0, 0], 20 - 2.0 * b)
        eixo = junta(f"{l}-hand") - junta(f"{l}-elbow")
        g[f"{l}-mao"] = rot([0, 0, 1], s * 4) @ rot([1, 0, 0], 8) @ rot(eixo, -s * GIRO_MAO)
        g[f"{l}-coxa"] = rot([0, 0, 1], -s * 1.5)
        for d in range(1, 6):
            for f in range(1, 4):
                nome = f"{l}-finger{d}-{f}"
                if d == 1:
                    g[nome] = rot([0, 1, 0], -s * 5)
                    continue
                # Curva o dedo para a palma: eixo que passa pelos nós da mão.
                nos = junta(f"{l}-finger-5-1") - junta(f"{l}-finger-2-1")
                g[nome] = rot(nos, -s * (9 + 3 * (d - 2)) * (1 if f == 1 else 1.4))
    g["torax"] = rot([0, 1, 0], 2.2 * b) @ rot([0, 0, 1], 0.8 * b)
    g["cabeca"] = rot([0, 1, 0], -4 * b) @ rot([1, 0, 0], 1.0 * b)
    return g


def matrizes(balanco=0.0):
    giros, m = giros_da_pose(balanco), {}
    for o, (pai, j) in OSSOS.items():
        p = junta(j)
        r = giros.get(o, np.eye(3))
        local = np.eye(4)
        local[:3, :3] = r
        local[:3, 3] = p - r @ p
        m[o] = local if pai is None else m[pai] @ local
    return m, sum(PESO[o][:, None, None] * m[o] for o in OSSOS)


M_OSSO, M = matrizes()


def posar(v, m=M):
    return np.einsum("nij,nj->ni", m[:, :3, :3], v) + m[:, :3, 3]


def girar(d):
    return np.einsum("nij,nj->ni", M[:, :3, :3], d)


def junta_posada(nome, osso):
    return (M_OSSO[osso] @ np.append(junta(nome), 1))[:3]


# ---------- corpo final: só a pele e os olhos ----------

olhos = [i for g in ("helper-l-eye", "helper-r-eye") for i in GRUPOS[g]]
usados = np.array(list(range(N_CORPO)) + olhos)
novo = -np.ones(TOTAL, int)
novo[usados] = np.arange(len(usados))
tris = []
for g, f in QUADS:
    if g not in ("body", "helper-l-eye", "helper-r-eye"):
        continue
    f = [novo[i] for i in f]
    tris.append((f[0], f[1], f[2]))
    if len(f) == 4:
        tris.append((f[0], f[2], f[3]))
TRIS = np.array(tris)
# Vértice que nenhum triângulo usa não vai no arquivo.
vivos = np.unique(TRIS)
renum = -np.ones(len(usados), int)
renum[vivos] = np.arange(len(vivos))
TRIS, usados = renum[TRIS], usados[vivos]

V = posar(neutro)[usados] * DM
chao = V[:, 1].min()
V[:, 1] -= chao
ALTURA = V[:, 1].max()
P = {o: w[usados] for o, w in PESO.items()}
MACRO = {n: girar(d)[usados] * DM for n, d in macros.items()}
for n, d in MACRO.items():
    # A altura é fixada pelo app: a variação não pode crescer nem afundar o corpo.
    v = V + d
    v = (v - [0, v[:, 1].min(), 0]) * (ALTURA / (v[:, 1].max() - v[:, 1].min()))
    MACRO[n] = v - V
_, M_BAL = matrizes(1.0)
BALANCO = (posar(neutro, M_BAL) - posar(neutro))[usados] * DM


def ponto(nome, osso):
    return junta_posada(nome, osso) * DM - [0, chao, 0]


# ---------- por onde a fita passa ----------

braco = P["l-braco"] + P["l-antebraco"] + P["l-mao"] + sum(P[f"l-finger{d}-{s}"] for d in range(1, 6) for s in range(1, 4))
braco_r = P["r-braco"] + P["r-antebraco"] + P["r-mao"] + sum(P[f"r-finger{d}-{s}"] for d in range(1, 6) for s in range(1, 4))
PARTE = {
    "corpo": np.ones(len(V), bool),
    "tronco": (braco < 0.5) & (braco_r < 0.5),
    "l-braco": braco > 0.35, "r-braco": braco_r > 0.35,
    "l-perna": (V[:, 0] > 0) & (braco < 0.05), "r-perna": (V[:, 0] < 0) & (braco_r < 0.05),
}


def fatia(v, p, n, parte):
    """Corta a malha pelo plano e devolve o contorno convexo (é assim que a fita se apoia):
    lista de (vértice a, vértice b, t) em ordem, com a posição em a + t(b - a)."""
    n = n / np.linalg.norm(n)
    d = (v - p) @ n
    ok = PARTE[parte]
    ar = np.concatenate([TRIS[:, [0, 1]], TRIS[:, [1, 2]], TRIS[:, [2, 0]]])
    ar = np.unique(np.sort(ar, 1), axis=0)
    ar = ar[ok[ar].all(1) & (d[ar[:, 0]] * d[ar[:, 1]] < 0)]
    t = d[ar[:, 0]] / (d[ar[:, 0]] - d[ar[:, 1]])
    pts = v[ar[:, 0]] + t[:, None] * (v[ar[:, 1]] - v[ar[:, 0]])
    u = np.cross(n, [0, 0, 1.0])
    u /= np.linalg.norm(u)
    w = np.cross(n, u)
    xy = np.stack([pts @ u, pts @ w], 1)
    ordem = sorted(range(len(xy)), key=lambda i: tuple(xy[i]))

    def curva(o, a, b):
        (ax, ay), (bx, by) = xy[a] - xy[o], xy[b] - xy[o]
        return ax * by - ay * bx

    def meia(idx):
        c = []
        for i in idx:
            while len(c) > 1 and curva(c[-2], c[-1], i) <= 1e-9:
                c.pop()
            c.append(i)
        return c[:-1]

    casco = meia(ordem) + meia(ordem[::-1])
    return ar[casco], t[casco]


def contorno(v, anel):
    a, t = anel
    p = v[a[:, 0]] + t[:, None] * (v[a[:, 1]] - v[a[:, 0]])
    return np.linalg.norm(p - np.roll(p, -1, 0), axis=1).sum()


def perfil(v, ys, parte):
    return [contorno(v, fatia(v, np.array([0, y, 0]), np.array([0, 1.0, 0]), parte)) for y in ys]


y_ombro = ponto("l-shoulder", "l-braco")[1]
y_pescoco = ponto("neck", "pescoco")[1]
y_cabeca = ponto("head", "cabeca")[1]
y_virilha = ponto("l-upper-leg", "l-coxa")[1]
y_pelve = ponto("pelvis", "tronco")[1]

ys = np.arange(y_virilha - 12, y_ombro - 8, 0.5)
per = np.array(perfil(V, ys, "tronco"))
faixa = lambda a, b: (ys > a) & (ys < b)
f_cint = faixa(y_pelve + 8, y_ombro - 22)
Y_CINTURA = ys[f_cint][per[f_cint].argmin()]
f_quad = faixa(y_virilha - 9, y_pelve + 2)
Y_QUADRIL = ys[f_quad][per[f_quad].argmax()]
f_peito = faixa(y_ombro - 18, y_ombro - 9)
Y_PEITO = ys[f_peito][per[f_peito].argmax()]
Y_ABDOMEN = Y_CINTURA - 0.42 * (Y_CINTURA - Y_QUADRIL)
Y_OMBROS = y_ombro - 2.5
Y_PESC = y_pescoco + 0.55 * (y_cabeca - y_pescoco)
if "--perfil" in sys.argv:
    print(dict(altura=ALTURA, ombro=y_ombro, pescoco=y_pescoco, cabeca=y_cabeca, virilha=y_virilha, pelve=y_pelve,
               cintura=Y_CINTURA, quadril=Y_QUADRIL, peito=Y_PEITO, abdomen=Y_ABDOMEN))

cima = np.array([0, 1.0, 0])
SITIOS = {
    "pescoco": (np.array([0, Y_PESC, 0]), np.array([0, 1, 0.28]), "tronco"),
    "ombros": (np.array([0, Y_OMBROS, 0]), cima, "corpo"),
    "peito": (np.array([0, Y_PEITO, 0]), cima, "tronco"),
    "cintura": (np.array([0, Y_CINTURA, 0]), cima, "tronco"),
    "abdomen": (np.array([0, Y_ABDOMEN, 0]), cima, "tronco"),
    "quadril": (np.array([0, Y_QUADRIL, 0]), cima, "tronco"),
}
EIXOS = {}
for l, lado in (("l", "e"), ("r", "d")):
    omb, cot, mao = ponto(f"{l}-shoulder", f"{l}-braco"), ponto(f"{l}-elbow", f"{l}-antebraco"), ponto(f"{l}-hand", f"{l}-mao")
    qua, joe, tor = ponto(f"{l}-upper-leg", f"{l}-coxa"), ponto(f"{l}-knee", f"{l}-canela"), ponto(f"{l}-ankle", f"{l}-pe")
    for nome, a, b, f, parte in (
        ("braco", omb, cot, 0.56, "braco"), ("antebraco", cot, mao, 0.24, "braco"),
        ("coxa", qua, joe, 0.40, "perna"), ("panturrilha", joe, tor, 0.30, "perna"),
    ):
        eixo = b - a
        SITIOS[f"{nome}_{lado}"] = (a + f * eixo, eixo * [1, 1, 1] if parte == "braco" else cima, f"{l}-{parte}")
        EIXOS[f"{nome}_{lado}"] = (a, b, f)

ANEIS = {n: fatia(V, *s) for n, s in SITIOS.items()}

# ---------- variações de cada medida ----------


def morro(x, a, m, b):
    """0 em a, 1 em m, 0 em b, com subida e descida suaves."""
    x = np.asarray(x, float)
    s = np.where(x < m, (x - a) / (m - a), (b - x) / (b - m)) if a < b else morro(-x, -a, -m, -b)
    s = np.clip(s, 0, 1)
    return s * s * (3 - 2 * s) if a < b else s


# Centro do tronco em cada altura: a fita cresce para longe dele.
alturas_c = np.arange(Y_QUADRIL - 25, y_cabeca + 8, 1.0)
centro_z = []
for y in alturas_c:
    a, t = fatia(V, np.array([0, y, 0]), cima, "tronco")
    z = V[a[:, 0], 2] + t * (V[a[:, 1], 2] - V[a[:, 0], 2])
    centro_z.append((z.min() + z.max()) / 2)
cz = np.interp(V[:, 1], alturas_c, centro_z)
radial = np.stack([V[:, 0], np.zeros(len(V)), V[:, 2] - cz], 1)
no_tronco = 1 - np.clip(braco + braco_r, 0, 1)

LOCAL = {}
faixas = {
    "pescoco": (y_pescoco - 3.5, Y_PESC, y_cabeca + 5),
    "ombros": (Y_PEITO, Y_OMBROS, y_pescoco + 1.5),
    "peito": (Y_CINTURA, Y_PEITO, Y_OMBROS + 2),
    "cintura": (Y_ABDOMEN, Y_CINTURA, Y_PEITO),
    "abdomen": (Y_QUADRIL, Y_ABDOMEN, Y_CINTURA),
    "quadril": (Y_QUADRIL - 17, Y_QUADRIL, Y_ABDOMEN),
}
# Quanto cada braço, inteiro, se afasta quando o tronco cresce atrás dele.
empurra = {"ombros": 1.0, "peito": 0.55}
for n, (a, m, b) in faixas.items():
    d = morro(V[:, 1], a, m, b)[:, None] * radial * no_tronco[:, None]
    if n in empurra:
        x = abs(ponto("l-shoulder", "l-braco")[0]) * empurra[n]
        d[:, 0] += x * (np.clip(braco, 0, 1) - np.clip(braco_r, 0, 1))
    LOCAL[n] = d
for n, (a, b, f) in EIXOS.items():
    eixo = b - a
    comp = np.linalg.norm(eixo)
    u = eixo / comp
    s = (V - a) @ u / comp
    l = "l" if n.endswith("_e") else "r"
    if n.startswith(("braco", "antebraco")):
        fora = morro(braco if l == "l" else braco_r, 0.35, 0.85, 1e3)
        limites = (0.02, f, 1.02) if n.startswith("braco") else (-0.12, f, 1.0)
    else:
        fora = np.clip((V[:, 0] if l == "l" else -V[:, 0]) / 2.5, 0, 1) * no_tronco
        limites = (-0.02, f, 1.0) if n.startswith("coxa") else (-0.02, f, 0.95)
    # Uma curva no lugar do eixo reto: o centro da perna e do braço não fica na linha das juntas.
    dentro = (fora > 0.9) & (s > limites[0]) & (s < limites[2])
    c = np.stack([np.polyval(np.polyfit(s[dentro], V[dentro][:, k], 3), np.clip(s, *limites[::2])) for k in range(3)], 1)
    r = V - c
    r -= (r @ u)[:, None] * u
    LOCAL[n] = morro(s, *limites)[:, None] * r * fora[:, None]

# Respirar: peito abre e sobe um pouco, ombros e cabeça acompanham.
sobe = 1 / (1 + np.exp(-(V[:, 1] - (Y_PEITO - 6)) / 4))
RESPIRO = LOCAL["peito"] * 0.016 + morro(V[:, 1], Y_CINTURA - 4, Y_PEITO - 4, Y_OMBROS)[:, None] * radial * no_tronco[:, None] * [0, 0, 0.022]
RESPIRO[:, 1] += 0.35 * sobe

# ---------- tabela de músculo x gordura ----------

GRADE = np.linspace(-1, 1, 9)


def macro(m, g):
    return V + abs(m) * MACRO["musculo+" if m >= 0 else "musculo-"] + abs(g) * MACRO["gordura+" if g >= 0 else "gordura-"]


def volume_litros(v):
    a, b, c = v[TRIS[:, 0]], v[TRIS[:, 1]], v[TRIS[:, 2]]
    return np.einsum("ij,ij->i", a, np.cross(b, c)).sum() / 6 / 1000


tabela = [[volume_litros(macro(m, g))] + [contorno(macro(m, g), ANEIS[n]) for n in ANEIS] for m in GRADE for g in GRADE]

# ---------- arquivo ----------
# "NXC1", tamanho do cabeçalho, cabeçalho JSON, blocos binários na ordem do cabeçalho.
# O arquivo inteiro vai comprimido (gzip) e o navegador descomprime.

blocos, deslocamento = [], 0


def bloco(arr, tipo):
    global deslocamento
    b = np.asarray(arr).astype(tipo).tobytes()
    b += b"\0" * (-len(b) % 4)
    blocos.append(b)
    inicio = deslocamento
    deslocamento += len(b)
    return inicio


def variacao(d):
    q = np.round(d / PASSO_DELTA)
    idx = np.nonzero(np.abs(q).max(1) >= 1)[0]
    return {"n": len(idx), "indices": bloco(idx, "<u2"), "deltas": bloco(q[idx].T, "<i2")}


# Bermuda: a cor muda ali, para o boneco não parecer uma estátua nua. Aqui vai só quem é
# perna ou quadril (a mão passa na mesma altura); a barra reta quem corta é o app.
bermuda = (P["l-coxa"] + P["r-coxa"] + P["tronco"] + P["l-canela"] + P["r-canela"]) > 0.5

cab = {
    "altura": round(float(ALTURA), 3), "vertices": len(V), "triangulos": len(TRIS), "bermuda_de": round(float(y_virilha - 19), 2), "bermuda_ate": round(float(Y_ABDOMEN - 3), 2), "passo_base": PASSO_BASE, "passo_delta": PASSO_DELTA,
    "posicoes": bloco(np.round((V - [0, 100, 0]) / PASSO_BASE).T, "<i2"), "faces": bloco(TRIS, "<u2"), "bermuda": bloco(bermuda, "u1"),
    "macro": {n: variacao(d) for n, d in MACRO.items()},
    "local": {n: variacao(d) for n, d in LOCAL.items()},
    "respiro": variacao(RESPIRO * 10), "balanco": variacao(BALANCO),
    "aneis": {n: {"n": len(t), "arestas": bloco(a, "<u2"), "t": bloco(t, "<f4")} for n, (a, t) in ANEIS.items()},
    "grade": [round(float(x), 4) for x in GRADE], "tabela": bloco(np.array(tabela), "<f4"),
}
texto = json.dumps(cab, separators=(",", ":")).encode()
texto += b" " * (-len(texto) % 4)
bruto = b"NXC1" + struct.pack("<I", len(texto)) + texto + b"".join(blocos)
SAIDA.parent.mkdir(parents=True, exist_ok=True)
SAIDA.write_bytes(gzip.compress(bruto, 9, mtime=0))
print(f"{len(V)} vértices, {len(TRIS)} triângulos, {len(bruto) / 1e6:.2f} MB, comprimido {SAIDA.stat().st_size / 1e6:.2f} MB")
for n, a in ANEIS.items():
    print(f"  {n:14s} {contorno(V, a):6.1f} cm  {len(a[1])} pontos")
print(f"  volume {volume_litros(V):.1f} L, altura {ALTURA:.1f} cm")
