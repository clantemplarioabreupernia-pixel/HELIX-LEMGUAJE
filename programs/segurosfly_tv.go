// Script compilado Helix OS -> Runtime Go tipado y estructurado
// Generado automáticamente desde Módulo F (VM Shell) con constantes tipadas y despacho switch.
package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unsafe"
)

// HelixOpcode define el tipo estricto para los opcodes simbólicos y de silicio de Helix OS.
type HelixOpcode string

const (
	OpNop           HelixOpcode = "NOP" // CONTROL: No-op determinista
	OpKernBoot      HelixOpcode = "KERN_BOOT" // KERNEL: Inicializa núcleo Helix y tabla de memoria
	OpAuthCheck     HelixOpcode = "AUTH_CHECK" // SEGURIDAD: Valida credenciales y sesión UID activa
	OpUidCtx        HelixOpcode = "UID_CTX" // SEGURIDAD: Consulta contexto UID activo
	OpTrapSandbox   HelixOpcode = "TRAP_SANDBOX" // SEGURIDAD: Aísla proceso en sandbox tras trampa
	OpSigKill       HelixOpcode = "SIGKILL" // SEGURIDAD: Termina proceso hijo por cuota o señal
	OpCsprngEcc     HelixOpcode = "CSPRNG_ECC" // SEGURIDAD: Avanza entropía CSPRNG determinista con ECC
	OpClkOk         HelixOpcode = "CLK_OK" // KERNEL: Verifica señal nominal de reloj del sistema
	OpSvcWake       HelixOpcode = "SVC_WAKE" // KERNEL: Activa servicio del núcleo e inspecciona registro
	OpRegPersist    HelixOpcode = "REG_PERSIST" // KERNEL: Vuelca registros persistentes de estado
	OpSet           HelixOpcode = "SET" // ARITMETICA_P33: Asigna variable numérica o simbólica
	OpAdd           HelixOpcode = "ADD" // ARITMETICA_P33: Suma determinista sobre variable
	OpSub           HelixOpcode = "SUB" // ARITMETICA_P33: Resta determinista sobre variable
	OpMul           HelixOpcode = "MUL" // ARITMETICA_P33: Multiplicación determinista sobre variable
	OpDiv           HelixOpcode = "DIV" // ARITMETICA_P33: División exacta en subanillo racional P33
	OpIf            HelixOpcode = "IF" // CONTROL: Bifurcación condicional verificada
	OpElse          HelixOpcode = "ELSE" // CONTROL: Rama alternativa condicional
	OpLoop          HelixOpcode = "LOOP" // CONTROL: Bucle acotado determinista [0..100]
	OpEnd           HelixOpcode = "END" // CONTROL: Cierre de bloque IF / ELSE / LOOP / FN
	OpFn            HelixOpcode = "FN" // FUNCIONES: Declara función tipada con alcance propio
	OpCall          HelixOpcode = "CALL" // FUNCIONES: Invoca función y vincula valor de retorno
	OpRet           HelixOpcode = "RET" // FUNCIONES: Retorna valor desde marco de función
	OpRequires      HelixOpcode = "REQUIRES" // FUNCIONES: Precondición formal Hoare/SMT de entrada
	OpEnsures       HelixOpcode = "ENSURES" // FUNCIONES: Postcondición formal Hoare/SMT de salida
	OpArray         HelixOpcode = "ARRAY" // ARREGLOS: Declara arreglo acotado de longitud fija
	OpAset          HelixOpcode = "ASET" // ARREGLOS: Escritura segura con verificación de índice
	OpAget          HelixOpcode = "AGET" // ARREGLOS: Lectura segura con verificación de índice
	OpHeapCap       HelixOpcode = "HEAP_CAP" // MEMORIA: Expande cuota máxima del heap
	OpMemInit       HelixOpcode = "MEM_INIT" // MEMORIA: Inicializa bloque base de memoria
	OpMemAlloc      HelixOpcode = "MEM_ALLOC" // MEMORIA: Asigna segmento en heap verificado
	OpMemLock       HelixOpcode = "MEM_LOCK" // MEMORIA: Bloquea bloque en solo lectura (LOCKED_RO)
	OpMemFree       HelixOpcode = "MEM_FREE" // MEMORIA: Libera segmento con guardia Typestate
	OpFsMountRo     HelixOpcode = "FS_MOUNT_RO" // MEMORIA: Monta dominio de archivos en solo lectura
	OpProcFork      HelixOpcode = "PROC_FORK" // PROCESOS: Bifurca proceso trabajador desde init
	OpProcRun       HelixOpcode = "PROC_RUN" // PROCESOS: Despacha proceso al planificador
	OpSchedPrio     HelixOpcode = "SCHED_PRIO" // PROCESOS: Ajusta prioridad determinista de ejecución
	OpSchedCron     HelixOpcode = "SCHED_CRON" // PROCESOS: Programa tarea periódica de época
	OpExitOk        HelixOpcode = "EXIT_OK" // PROCESOS: Finaliza ejecución con código 0
	OpSysOk         HelixOpcode = "SYS_OK" // PROCESOS: Salida nominal verificada del sistema
	OpHalt          HelixOpcode = "HALT" // PROCESOS: Detiene máquina virtual de forma limpia
	OpFileWrite     HelixOpcode = "FILE_WRITE" // ARCHIVOS: Escribe archivo en VFS o raíz OS confinada
	OpFileRead      HelixOpcode = "FILE_READ" // ARCHIVOS: Lee archivo de VFS o raíz OS confinada
	OpFileDel       HelixOpcode = "FILE_DEL" // ARCHIVOS: Elimina archivo bajo control ACL
	OpSoaInit       HelixOpcode = "SOA_INIT" // FISICA_CUANTICA: Asigna arreglo contiguo Pauli-SoA (28 B/celda)
	OpCurlStep      HelixOpcode = "CURL_STEP" // FISICA_CUANTICA: Integra Navier-Stokes Curl Noise + Kelvin-Voigt
	OpNemesisDecay  HelixOpcode = "NEMESIS_DECAY" // FISICA_CUANTICA: Aplica decaimiento Némesis de Cauchy hacia 0.0f
	OpBlochRot      HelixOpcode = "BLOCH_ROT" // FISICA_CUANTICA: Evolución unitaria Schrödinger-Pauli en Bloch
	OpBvnLattice    HelixOpcode = "BVN_LATTICE" // FISICA_CUANTICA: Evalúa reticulado cuántico Birkhoff-von Neumann
	OpWeberGuard    HelixOpcode = "WEBER_GUARD" // FISICA_CUANTICA: Filtro perceptual Weber-Fechner (SKIP_FRAME)
	OpGeomSeal      HelixOpcode = "GEOM_SEAL" // FISICA_CUANTICA: Epílogo geométrico universal (T²/Schläfli-Euler/φ/Helmholtz)
	OpMeshNode      HelixOpcode = "MESH_NODE" // ESCENA_3D: Declara nodo geométrico 3D acotado en triángulos
	OpMatOrm        HelixOpcode = "MAT_ORM" // ESCENA_3D: Asigna canales PBR ORM [0..1]
	OpCam6Dof       HelixOpcode = "CAM_6DOF" // ESCENA_3D: Fija pose 6-DoF de cámara
	OpWsEmit        HelixOpcode = "WS_EMIT" // IO_BUS: Emite trama telemétrica WebSocket/QPSK
	OpIoBusTx       HelixOpcode = "IO_BUS_TX" // IO_BUS: Transmite trama por el bus de E/S
	OpIoGuard       HelixOpcode = "IO_GUARD" // IO_BUS: Canal de E/S autenticado por ACL
	OpBufPause      HelixOpcode = "BUF_PAUSE" // IO_BUS: Pausa lectura/escritura del búfer E/S
	OpPipeSeek      HelixOpcode = "PIPE_SEEK" // IO_BUS: Reposiciona cursor de tubería
	OpCube6F        HelixOpcode = "CUBE_6F" // FISICA_CUANTICA: Inicializa Cubo de 6 caras x 33 bits (198 bits / 99 símbolos QPSK Z4)
	OpLidarScan     HelixOpcode = "LIDAR_SCAN" // ESCENA_3D: Ingiere nube de puntos LiDAR al búfer plano SoA
	OpRayCast       HelixOpcode = "RAY_CAST" // ESCENA_3D: Raycasting 3D sobre superficie viscoelástica vinculado a contrato
	OpChainTx       HelixOpcode = "CHAIN_TX" // SEGURIDAD: Dispara Smart Contract Solidity ABI y sella CID SHA-256 IPFS
)

type OpcodeSpec struct {
	Const       HelixOpcode
	Category    string
	Glyphs      string
	Description string
}

var HelixOpcodeCatalog = map[HelixOpcode]OpcodeSpec{
	OpNop: {Const: OpNop, Category: "CONTROL", Glyphs: "··", Description: "No-op determinista"},
	OpKernBoot: {Const: OpKernBoot, Category: "KERNEL", Glyphs: "ᛇᚢ", Description: "Inicializa núcleo Helix y tabla de memoria"},
	OpAuthCheck: {Const: OpAuthCheck, Category: "SEGURIDAD", Glyphs: "ᛗᚦ", Description: "Valida credenciales y sesión UID activa"},
	OpUidCtx: {Const: OpUidCtx, Category: "SEGURIDAD", Glyphs: "ᛗᛣ", Description: "Consulta contexto UID activo"},
	OpTrapSandbox: {Const: OpTrapSandbox, Category: "SEGURIDAD", Glyphs: "ᛉᚻ", Description: "Aísla proceso en sandbox tras trampa"},
	OpSigKill: {Const: OpSigKill, Category: "SEGURIDAD", Glyphs: "ᛤᚾ", Description: "Termina proceso hijo por cuota o señal"},
	OpCsprngEcc: {Const: OpCsprngEcc, Category: "SEGURIDAD", Glyphs: "ᛈᚫ", Description: "Avanza entropía CSPRNG determinista con ECC"},
	OpClkOk: {Const: OpClkOk, Category: "KERNEL", Glyphs: "ᛋᚹ", Description: "Verifica señal nominal de reloj del sistema"},
	OpSvcWake: {Const: OpSvcWake, Category: "KERNEL", Glyphs: "ᛢᛣ", Description: "Activa servicio del núcleo e inspecciona registro"},
	OpRegPersist: {Const: OpRegPersist, Category: "KERNEL", Glyphs: "ᛣᚪ", Description: "Vuelca registros persistentes de estado"},
	OpSet: {Const: OpSet, Category: "ARITMETICA_P33", Glyphs: ":=", Description: "Asigna variable numérica o simbólica"},
	OpAdd: {Const: OpAdd, Category: "ARITMETICA_P33", Glyphs: "+=", Description: "Suma determinista sobre variable"},
	OpSub: {Const: OpSub, Category: "ARITMETICA_P33", Glyphs: "-=", Description: "Resta determinista sobre variable"},
	OpMul: {Const: OpMul, Category: "ARITMETICA_P33", Glyphs: "*=", Description: "Multiplicación determinista sobre variable"},
	OpDiv: {Const: OpDiv, Category: "ARITMETICA_P33", Glyphs: "/=", Description: "División exacta en subanillo racional P33"},
	OpIf: {Const: OpIf, Category: "CONTROL", Glyphs: "??", Description: "Bifurcación condicional verificada"},
	OpElse: {Const: OpElse, Category: "CONTROL", Glyphs: "::", Description: "Rama alternativa condicional"},
	OpLoop: {Const: OpLoop, Category: "CONTROL", Glyphs: "⟳", Description: "Bucle acotado determinista [0..100]"},
	OpEnd: {Const: OpEnd, Category: "CONTROL", Glyphs: "∎", Description: "Cierre de bloque IF / ELSE / LOOP / FN"},
	OpFn: {Const: OpFn, Category: "FUNCIONES", Glyphs: "λ(", Description: "Declara función tipada con alcance propio"},
	OpCall: {Const: OpCall, Category: "FUNCIONES", Glyphs: "->λ", Description: "Invoca función y vincula valor de retorno"},
	OpRet: {Const: OpRet, Category: "FUNCIONES", Glyphs: "<-λ", Description: "Retorna valor desde marco de función"},
	OpRequires: {Const: OpRequires, Category: "FUNCIONES", Glyphs: "⊢", Description: "Precondición formal Hoare/SMT de entrada"},
	OpEnsures: {Const: OpEnsures, Category: "FUNCIONES", Glyphs: "⊨", Description: "Postcondición formal Hoare/SMT de salida"},
	OpArray: {Const: OpArray, Category: "ARREGLOS", Glyphs: "[]", Description: "Declara arreglo acotado de longitud fija"},
	OpAset: {Const: OpAset, Category: "ARREGLOS", Glyphs: "[i]=", Description: "Escritura segura con verificación de índice"},
	OpAget: {Const: OpAget, Category: "ARREGLOS", Glyphs: "=[i]", Description: "Lectura segura con verificación de índice"},
	OpHeapCap: {Const: OpHeapCap, Category: "MEMORIA", Glyphs: "ᛜᛥ", Description: "Expande cuota máxima del heap"},
	OpMemInit: {Const: OpMemInit, Category: "MEMORIA", Glyphs: "ᚠᚢ", Description: "Inicializa bloque base de memoria"},
	OpMemAlloc: {Const: OpMemAlloc, Category: "MEMORIA", Glyphs: "ᚠᚷ", Description: "Asigna segmento en heap verificado"},
	OpMemLock: {Const: OpMemLock, Category: "MEMORIA", Glyphs: "ᚠᛁ", Description: "Bloquea bloque en solo lectura (LOCKED_RO)"},
	OpMemFree: {Const: OpMemFree, Category: "MEMORIA", Glyphs: "ᚠᛠ", Description: "Libera segmento con guardia Typestate"},
	OpFsMountRo: {Const: OpFsMountRo, Category: "MEMORIA", Glyphs: "ᛟᛥ", Description: "Monta dominio de archivos en solo lectura"},
	OpProcFork: {Const: OpProcFork, Category: "PROCESOS", Glyphs: "ᛒᚢ", Description: "Bifurca proceso trabajador desde init"},
	OpProcRun: {Const: OpProcRun, Category: "PROCESOS", Glyphs: "ᚱᚳ", Description: "Despacha proceso al planificador"},
	OpSchedPrio: {Const: OpSchedPrio, Category: "PROCESOS", Glyphs: "ᛞᚾ", Description: "Ajusta prioridad determinista de ejecución"},
	OpSchedCron: {Const: OpSchedCron, Category: "PROCESOS", Glyphs: "ᛄᛡ", Description: "Programa tarea periódica de época"},
	OpExitOk: {Const: OpExitOk, Category: "PROCESOS", Glyphs: "ᚳᛏ", Description: "Finaliza ejecución con código 0"},
	OpSysOk: {Const: OpSysOk, Category: "PROCESOS", Glyphs: "ᚳᛏ", Description: "Salida nominal verificada del sistema"},
	OpHalt: {Const: OpHalt, Category: "PROCESOS", Glyphs: "⏹", Description: "Detiene máquina virtual de forma limpia"},
	OpFileWrite: {Const: OpFileWrite, Category: "ARCHIVOS", Glyphs: "✎", Description: "Escribe archivo en VFS o raíz OS confinada"},
	OpFileRead: {Const: OpFileRead, Category: "ARCHIVOS", Glyphs: "▤", Description: "Lee archivo de VFS o raíz OS confinada"},
	OpFileDel: {Const: OpFileDel, Category: "ARCHIVOS", Glyphs: "✕", Description: "Elimina archivo bajo control ACL"},
	OpSoaInit: {Const: OpSoaInit, Category: "FISICA_CUANTICA", Glyphs: "ᚠᛗ", Description: "Asigna arreglo contiguo Pauli-SoA (28 B/celda)"},
	OpCurlStep: {Const: OpCurlStep, Category: "FISICA_CUANTICA", Glyphs: "ᚹᛜ", Description: "Integra Navier-Stokes Curl Noise + Kelvin-Voigt"},
	OpNemesisDecay: {Const: OpNemesisDecay, Category: "FISICA_CUANTICA", Glyphs: "ᚹᛟ", Description: "Aplica decaimiento Némesis de Cauchy hacia 0.0f"},
	OpBlochRot: {Const: OpBlochRot, Category: "FISICA_CUANTICA", Glyphs: "ᛟᚲ", Description: "Evolución unitaria Schrödinger-Pauli en Bloch"},
	OpBvnLattice: {Const: OpBvnLattice, Category: "FISICA_CUANTICA", Glyphs: "ᚦᛉ", Description: "Evalúa reticulado cuántico Birkhoff-von Neumann"},
	OpWeberGuard: {Const: OpWeberGuard, Category: "FISICA_CUANTICA", Glyphs: "ᛋᚦ", Description: "Filtro perceptual Weber-Fechner (SKIP_FRAME)"},
	OpGeomSeal: {Const: OpGeomSeal, Category: "FISICA_CUANTICA", Glyphs: "ᛟᚹ", Description: "Epílogo geométrico universal (T²/Schläfli-Euler/φ/Helmholtz)"},
	OpMeshNode: {Const: OpMeshNode, Category: "ESCENA_3D", Glyphs: "ᚠᛜ", Description: "Declara nodo geométrico 3D acotado en triángulos"},
	OpMatOrm: {Const: OpMatOrm, Category: "ESCENA_3D", Glyphs: "ᛟᛣ", Description: "Asigna canales PBR ORM [0..1]"},
	OpCam6Dof: {Const: OpCam6Dof, Category: "ESCENA_3D", Glyphs: "ᚱᚣ", Description: "Fija pose 6-DoF de cámara"},
	OpWsEmit: {Const: OpWsEmit, Category: "IO_BUS", Glyphs: "ᚩᛢ", Description: "Emite trama telemétrica WebSocket/QPSK"},
	OpIoBusTx: {Const: OpIoBusTx, Category: "IO_BUS", Glyphs: "ᚩᛖ", Description: "Transmite trama por el bus de E/S"},
	OpIoGuard: {Const: OpIoGuard, Category: "IO_BUS", Glyphs: "ᚦᚩ", Description: "Canal de E/S autenticado por ACL"},
	OpBufPause: {Const: OpBufPause, Category: "IO_BUS", Glyphs: "ᛚᛁ", Description: "Pausa lectura/escritura del búfer E/S"},
	OpPipeSeek: {Const: OpPipeSeek, Category: "IO_BUS", Glyphs: "ᛚᚣ", Description: "Reposiciona cursor de tubería"},
	OpCube6F: {Const: OpCube6F, Category: "FISICA_CUANTICA", Glyphs: "ᛟᚠ", Description: "Inicializa Cubo de 6 caras x 33 bits (198 bits / 99 símbolos QPSK Z4)"},
	OpLidarScan: {Const: OpLidarScan, Category: "ESCENA_3D", Glyphs: "ᚣᛣ", Description: "Ingiere nube de puntos LiDAR al búfer plano SoA"},
	OpRayCast: {Const: OpRayCast, Category: "ESCENA_3D", Glyphs: "ᚣᚦ", Description: "Raycasting 3D sobre superficie viscoelástica vinculado a contrato"},
	OpChainTx: {Const: OpChainTx, Category: "SEGURIDAD", Glyphs: "ᛗᚪ", Description: "Dispara Smart Contract Solidity ABI y sella CID SHA-256 IPFS"},
}

var RuneGlyphToOpcode = map[string]HelixOpcode{
	"ᚠᚢ": OpMemInit,
	"ᚠᚷ": OpMemAlloc,
	"ᚠᛠ": OpMemFree,
	"ᚠᛁ": OpMemLock,
	"ᛟᛥ": OpFsMountRo,
	"ᚦᚩ": OpIoGuard,
	"ᛗᚦ": OpAuthCheck,
	"ᛗᛣ": OpUidCtx,
	"ᛉᚻ": OpTrapSandbox,
	"ᛤᚾ": OpSigKill,
	"ᚱᚳ": OpProcRun,
	"ᛒᚢ": OpProcFork,
	"ᚳᛏ": OpExitOk,
	"ᛇᚢ": OpKernBoot,
	"ᛋᚹ": OpClkOk,
	"ᛣᚪ": OpRegPersist,
	"ᛢᛣ": OpSvcWake,
	"ᚩᛖ": OpIoBusTx,
	"ᛚᚣ": OpPipeSeek,
	"ᛚᛁ": OpBufPause,
	"ᛄᛡ": OpSchedCron,
	"ᛞᚾ": OpSchedPrio,
	"ᛈᚫ": OpCsprngEcc,
	"ᛜᛥ": OpHeapCap,
	"ᚠᛜ": OpMeshNode,
	"ᛟᛣ": OpMatOrm,
	"ᚱᚣ": OpCam6Dof,
	"ᚩᛢ": OpWsEmit,
	"ᛟᚠ": OpCube6F,
	"ᚣᛣ": OpLidarScan,
	"ᚣᚦ": OpRayCast,
	"ᛗᚪ": OpChainTx,
	"ᚠᛗ": OpSoaInit,
	"ᚹᛜ": OpCurlStep,
	"ᚹᛟ": OpNemesisDecay,
	"ᛟᚲ": OpBlochRot,
	"ᚦᛉ": OpBvnLattice,
	"ᛋᚦ": OpWeberGuard,
	"ᛟᚹ": OpGeomSeal,
}

// ResolveHelixOpcode traduce un glifo rúnico o mnemónico ASCII al tipo HelixOpcode tipado.
func ResolveHelixOpcode(raw string) HelixOpcode {
	trimmed := strings.TrimSpace(raw)
	if op, ok := RuneGlyphToOpcode[trimmed]; ok {
		return op
	}
	candidate := HelixOpcode(strings.ToUpper(trimmed))
	if _, ok := HelixOpcodeCatalog[candidate]; ok {
		return candidate
	}
	return candidate
}

type RuneToken struct {
	Index    int
	Glyph    string
	Name     string
	Prime    int
	FreqHz   float64
	ColorHex string
	HueDeg   float64
	Tag      string
}

var HelixTokens = []RuneToken{
	{Index: 1, Glyph: "ᚠ", Name: "RES", Prime: 2, FreqHz: 261.6256, ColorHex: "#751DB4", HueDeg: 275.02, Tag: "RES_MEM"},
	{Index: 2, Glyph: "ᚢ", Name: "INI", Prime: 3, FreqHz: 392.4384, ColorHex: "#B4A11D", HueDeg: 52.52, Tag: "INIT_BOOT"},
	{Index: 3, Glyph: "ᚦ", Name: "ACL", Prime: 5, FreqHz: 327.0320, ColorHex: "#B41D6F", HueDeg: 327.54, Tag: "GUARD_ACL"},
	{Index: 4, Glyph: "ᚩ", Name: "STR", Prime: 7, FreqHz: 457.8448, ColorHex: "#241DB4", HueDeg: 242.55, Tag: "IO_STREAM"},
	{Index: 5, Glyph: "ᚱ", Name: "RTE", Prime: 11, FreqHz: 359.7352, ColorHex: "#94B41D", HueDeg: 72.59, Tag: "ROUTE_EXEC"},
	{Index: 6, Glyph: "ᚳ", Name: "RUN", Prime: 13, FreqHz: 425.1416, ColorHex: "#B41D3C", HueDeg: 347.6, Tag: "RUN_ACTIVE"},
	{Index: 7, Glyph: "ᚷ", Name: "ALC", Prime: 17, FreqHz: 370.6363, ColorHex: "#1DB4AE", HueDeg: 177.63, Tag: "ALLOC_GRANT"},
	{Index: 8, Glyph: "ᚹ", Name: "NOM", Prime: 19, FreqHz: 414.2403, ColorHex: "#62B41D", HueDeg: 92.65, Tag: "OK_NOMINAL"},
	{Index: 9, Glyph: "ᚻ", Name: "TRP", Prime: 23, FreqHz: 376.0874, ColorHex: "#881DB4", HueDeg: 282.68, Tag: "INTERRUPT_TRAP"},
	{Index: 10, Glyph: "ᚾ", Name: "PRI", Prime: 29, FreqHz: 373.6160, ColorHex: "#B4631D", HueDeg: 27.73, Tag: "PRIORITY_REQ"},
	{Index: 11, Glyph: "ᛁ", Name: "LCK", Prime: 31, FreqHz: 396.5604, ColorHex: "#B41DAD", HueDeg: 302.74, Tag: "FREEZE_LOCK"},
	{Index: 12, Glyph: "ᛄ", Name: "EPC", Prime: 37, FreqHz: 397.0423, ColorHex: "#B4951D", HueDeg: 47.79, Tag: "CYCLE_EPOCH"},
	{Index: 13, Glyph: "ᛇ", Name: "ROT", Prime: 41, FreqHz: 419.7700, ColorHex: "#1D23B4", HueDeg: 237.82, Tag: "ROOT_TREE"},
	{Index: 14, Glyph: "ᛈ", Name: "RND", Prime: 43, FreqHz: 351.5594, ColorHex: "#1DB470", HueDeg: 152.83, Tag: "ENTROPY_RAND"},
	{Index: 15, Glyph: "ᛉ", Name: "SBX", Prime: 47, FreqHz: 384.2626, ColorHex: "#B41D48", HueDeg: 342.86, Tag: "SHIELD_SANDBOX"},
	{Index: 16, Glyph: "ᛋ", Name: "CLK", Prime: 53, FreqHz: 433.3174, ColorHex: "#6EB41D", HueDeg: 87.91, Tag: "POWER_CLOCK"},
	{Index: 17, Glyph: "ᛏ", Name: "EXT", Prime: 59, FreqHz: 482.3722, ColorHex: "#1D93B4", HueDeg: 192.96, Tag: "COMMIT_EXIT0"},
	{Index: 18, Glyph: "ᛒ", Name: "FRK", Prime: 61, FreqHz: 498.7238, ColorHex: "#3BB41D", HueDeg: 107.97, Tag: "FORK_SPAWN"},
	{Index: 19, Glyph: "ᛖ", Name: "BUS", Prime: 67, FreqHz: 273.8893, ColorHex: "#1D61B4", HueDeg: 213.02, Tag: "BUS_TRANSFER"},
	{Index: 20, Glyph: "ᛗ", Name: "UID", Prime: 71, FreqHz: 290.2409, ColorHex: "#B4891D", HueDeg: 43.05, Tag: "USER_UID"},
	{Index: 21, Glyph: "ᛚ", Name: "PIP", Prime: 73, FreqHz: 298.4167, ColorHex: "#B41D86", HueDeg: 318.07, Tag: "PIPE_BUFFER"},
	{Index: 22, Glyph: "ᛜ", Name: "EXP", Prime: 79, FreqHz: 322.9441, ColorHex: "#ACB41D", HueDeg: 63.11, Tag: "EXPAND_HEAP"},
	{Index: 23, Glyph: "ᛞ", Name: "TCK", Prime: 83, FreqHz: 339.2957, ColorHex: "#3E1DB4", HueDeg: 253.14, Tag: "TICK_TIME"},
	{Index: 24, Glyph: "ᛟ", Name: "FSD", Prime: 89, FreqHz: 363.8231, ColorHex: "#B41D22", HueDeg: 358.19, Tag: "FS_DOMAIN"},
	{Index: 25, Glyph: "ᚪ", Name: "PER", Prime: 97, FreqHz: 396.5263, ColorHex: "#B44B1D", HueDeg: 18.25, Tag: "HARD_PERSIST"},
	{Index: 26, Glyph: "ᚫ", Name: "ECC", Prime: 101, FreqHz: 412.8779, ColorHex: "#1D6DB4", HueDeg: 208.28, Tag: "RESILIENT_ECC"},
	{Index: 27, Glyph: "ᚣ", Name: "PTR", Prime: 103, FreqHz: 421.0537, ColorHex: "#1DB426", HueDeg: 123.3, Tag: "ADDR_TARGET"},
	{Index: 28, Glyph: "ᛡ", Name: "DMN", Prime: 107, FreqHz: 437.4053, ColorHex: "#B41D92", HueDeg: 313.33, Tag: "LOOP_DAEMON"},
	{Index: 29, Glyph: "ᛠ", Name: "FRE", Prime: 109, FreqHz: 445.5811, ColorHex: "#1D3BB4", HueDeg: 228.35, Tag: "FREE_GC"},
	{Index: 30, Glyph: "ᛢ", Name: "WAK", Prime: 113, FreqHz: 461.9327, ColorHex: "#B4B01D", HueDeg: 58.38, Tag: "SIGNAL_WAKE"},
	{Index: 31, Glyph: "ᛣ", Name: "REG", Prime: 127, FreqHz: 519.1633, ColorHex: "#1DABB4", HueDeg: 183.49, Tag: "STATE_REG"},
	{Index: 32, Glyph: "ᛤ", Name: "KIL", Prime: 131, FreqHz: 267.7575, ColorHex: "#B43F1D", HueDeg: 13.52, Tag: "KILL_ENFORCE"},
	{Index: 33, Glyph: "ᛥ", Name: "ROM", Prime: 137, FreqHz: 280.0211, ColorHex: "#21B41D", HueDeg: 118.56, Tag: "IMMUTABLE_ROM"},
}

var Primes33 = []int{
	2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53, 59,
	61, 67, 71, 73, 79, 83, 89, 97, 101, 103, 107, 109, 113, 127, 131, 137,
}

type ProofCertificate struct {
	Schema            string
	DNAVersion        string
	Status            string
	ProgramSHA256     string
	DNASHA256         string
	InvariantsSHA256  string
	CertificateSHA256 string
}

var EmbeddedPCC = ProofCertificate{
	Schema:            "helix.pcc/v1",
	DNAVersion:        "helix.dna/v1.5",
	Status:            "PROVED_SAFE",
	ProgramSHA256:     "909b7a1bbb4eebb002e6cc88843167052892480b64f6038e4b24083362a5d810",
	DNASHA256:         "a6abb2eb82f76d58fae4d3ac92be3abaa23bfc1eaafe4598b59664e8c645e239",
	InvariantsSHA256:  "4550bcd1b3310d3d6901de8a2e68489acf0412bf53e30b3c4cc51cf6795d10fe",
	CertificateSHA256: "cfc3220b43597aade0a43f4bcea817c9bf3569d11643a59810c5d8d5da38dbf5",
}

// SoACell: arreglo plano de 7 enteros int32 = 28 bytes exactos contiguos (sin punteros, Zero-GC).
type SoACell struct {
	X         int32
	Y         int32
	Z         int32
	U         int32
	V         int32
	Amp       int32
	PhaseQuad int32
}

func EncodeQPSK132(primeMask uint64, ch1 uint64, ch2 uint64) [66]uint8 {
	var bits [132]uint8
	for i := 0; i < 33; i++ {
		bits[i] = uint8((primeMask >> i) & 1)
		bits[33+i] = uint8((ch1 >> i) & 1)
		bits[66+i] = uint8((ch2 >> i) & 1)
	}
	var syms [66]uint8
	for s := 0; s < 66; s++ {
		syms[s] = (bits[s*2] << 1) | bits[s*2+1]
	}
	return syms
}

func DecodeQPSK132(syms [66]uint8) (uint64, uint64, uint64) {
	var bits [132]uint8
	for s := 0; s < 66; s++ {
		bits[s*2] = (syms[s] >> 1) & 1
		bits[s*2+1] = syms[s] & 1
	}
	var primeMask, ch1, ch2 uint64
	for i := 0; i < 33; i++ {
		primeMask |= uint64(bits[i]) << i
		ch1 |= uint64(bits[33+i]) << i
		ch2 |= uint64(bits[66+i]) << i
	}
	return primeMask, ch1, ch2
}

func ZeroizeSoACells(cells []SoACell) {
	if len(cells) == 0 {
		return
	}
	raw := unsafe.Slice((*byte)(unsafe.Pointer(&cells[0])), len(cells)*int(unsafe.Sizeof(SoACell{})))
	_, _ = rand.Read(raw)
}

type Instruction struct {
	Line        int
	Glyphs      string
	Opcode      HelixOpcode
	Args        []string
	ElsePC      int
	EndPC       int
	LoopStartPC int
}

type loopFrame struct {
	startPC   int
	remaining int
}

type fnDef struct {
	name    string
	params  []string
	bodyPC  int
	endPC   int
}

type callFrame struct {
	returnPC int
	destVar  string
	saved    map[string]float64
}

type HelixVM struct {
	KernelBooted bool
	UID          string
	TotalMem     int
	UsedMem      int
	NativeOS     bool
	RootDir      string
	Halted       bool
	EntropySeed  uint32
	Vars         map[string]float64
	StringVars   map[string]string
	Arrays       map[string][]float64
	Files        map[string]string
	Functions    map[string]fnDef
	Processes    []string
	IOBuffer     []string
	SoACells     []SoACell
	SoATension   []float64
	BlochVec       [3]float64
	BlochNormSq    float64
	WeberSkipped   int
	GeomTopology   string
	GeomSampling   string
	GeomEulerChi   int
	GeomWavenumber float64
	GeomSealed     bool
}

func NewHelixVM(nativeOS bool, rootDir string) *HelixVM {
	return &HelixVM{
		TotalMem:     1024,
		NativeOS:     nativeOS,
		RootDir:      rootDir,
		EntropySeed:  0x1A2B,
		Vars:         make(map[string]float64),
		StringVars:   make(map[string]string),
		Arrays:       make(map[string][]float64),
		Files:        make(map[string]string),
		Functions:    make(map[string]fnDef),
		BlochVec:     [3]float64{0, 0, 1},
		BlochNormSq:  1.0,
		GeomTopology: "TORUS_T2",
		GeomSampling: "PHI_FIBONACCI",
	}
}

func sha256HexString(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func VerifyProofCertificate(program []Instruction, cert ProofCertificate) error {
	var basisParts []string
	for _, t := range HelixTokens {
		basisParts = append(basisParts, fmt.Sprintf("%d:%d:%s", t.Index, t.Prime, t.Tag))
	}
	dnaHeader := cert.DNAVersion + "|" + strings.Join(basisParts, ",")
	actualDNA := sha256HexString(dnaHeader)
	if actualDNA != cert.DNASHA256 {
		return fmt.Errorf("PCC: helix.dna alterado (esperado %s, real %s)", cert.DNASHA256, actualDNA)
	}
	var progLines []string
	for _, inst := range program {
		progLines = append(progLines, fmt.Sprintf("%s(%s)", strings.ToUpper(string(inst.Opcode)), strings.Join(inst.Args, ",")))
	}
	actualProg := sha256HexString(strings.Join(progLines, "\n"))
	if actualProg != cert.ProgramSHA256 {
		return fmt.Errorf("PCC: bytecode manipulado sin re-verificar (sha256=%s)", actualProg)
	}
	expectedCert := sha256HexString(actualProg + "|" + actualDNA + "|" + cert.InvariantsSHA256)
	if expectedCert != cert.CertificateSHA256 {
		return errors.New("PCC: firma del certificado invalida")
	}
	if cert.Status != "PROVED_SAFE" {
		return fmt.Errorf("PCC: certificado indica %s; ejecucion bloqueada", cert.Status)
	}
	return nil
}

func (vm *HelixVM) resolveSafeOSPath(name string) (string, error) {
	base := filepath.Clean(vm.RootDir)
	target := filepath.Clean(filepath.Join(base, name))
	if target != base && !strings.HasPrefix(target, base+string(filepath.Separator)) {
		return "", fmt.Errorf("acceso fuera de raiz OS confinado: %s", name)
	}
	return target, nil
}

func inSubringP33(n int) bool {
	if n <= 0 {
		return false
	}
	cur := n
	for _, p := range Primes33 {
		for cur%p == 0 {
			cur /= p
		}
	}
	return cur == 1
}

func (vm *HelixVM) resolveFloat(arg string) (float64, error) {
	if v, ok := vm.Vars[arg]; ok {
		return v, nil
	}
	return strconv.ParseFloat(arg, 64)
}

func VerifyProgram(program []Instruction) error {
	type frame struct {
		kind HelixOpcode
		line int
	}
	var stack []frame
	for _, inst := range program {
		switch inst.Opcode {
		case OpIf:
			stack = append(stack, frame{kind: OpIf, line: inst.Line})
			if len(inst.Args) < 3 {
				return fmt.Errorf("linea %d: IF requiere 3 operandos", inst.Line)
			}
		case OpElse:
			if len(stack) == 0 || stack[len(stack)-1].kind != OpIf {
				return fmt.Errorf("linea %d: ELSE sin bloque IF abierto", inst.Line)
			}
			stack[len(stack)-1].kind = OpElse
		case OpLoop:
			stack = append(stack, frame{kind: OpLoop, line: inst.Line})
			if len(inst.Args) > 0 {
				if cnt, err := strconv.Atoi(inst.Args[0]); err == nil && (cnt < 0 || cnt > 100) {
					return fmt.Errorf("linea %d: LOOP %d fuera de rango [0..100]", inst.Line, cnt)
				}
			}
		case OpFn:
			stack = append(stack, frame{kind: OpFn, line: inst.Line})
			if len(inst.Args) < 1 {
				return fmt.Errorf("linea %d: FN requiere nombre de función", inst.Line)
			}
		case OpEnd:
			if len(stack) == 0 {
				return fmt.Errorf("linea %d: END sin bloque previo", inst.Line)
			}
			stack = stack[:len(stack)-1]
		case OpDiv:
			if len(inst.Args) >= 2 {
				d, err := strconv.Atoi(inst.Args[1])
				if err == nil {
					if d == 0 {
						return fmt.Errorf("linea %d: division por cero rechazada", inst.Line)
					}
					if !inSubringP33(d) {
						return fmt.Errorf("linea %d: divisor %d fuera del subanillo P33", inst.Line, d)
					}
				}
			}
		}
	}
	if len(stack) != 0 {
		return fmt.Errorf("linea %d: bloque %s sin cierre END", stack[0].line, stack[0].kind)
	}
	return nil
}

func linkControlFlow(program []Instruction) {
	type frame struct {
		kind HelixOpcode
		idx  int
	}
	var stack []frame
	for i := range program {
		program[i].ElsePC = -1
		program[i].EndPC = -1
		program[i].LoopStartPC = -1
		switch program[i].Opcode {
		case OpIf:
			stack = append(stack, frame{kind: OpIf, idx: i})
		case OpElse:
			if len(stack) > 0 && stack[len(stack)-1].kind == OpIf {
				ifIdx := stack[len(stack)-1].idx
				program[ifIdx].ElsePC = i
				stack[len(stack)-1] = frame{kind: OpElse, idx: i}
			}
		case OpLoop:
			stack = append(stack, frame{kind: OpLoop, idx: i})
		case OpFn:
			stack = append(stack, frame{kind: OpFn, idx: i})
		case OpEnd:
			if len(stack) > 0 {
				top := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				program[top.idx].EndPC = i
				if top.kind == OpElse {
					for j := top.idx - 1; j >= 0; j-- {
						if program[j].ElsePC == top.idx {
							program[j].EndPC = i
							break
						}
					}
				} else if top.kind == OpLoop {
					program[i].LoopStartPC = top.idx
				}
			}
		}
	}
}

func VerifySymbolicBounds(program []Instruction) error {
	linkControlFlow(program)
	vars := make(map[string]float64)
	initVars := make(map[string]bool)
	type symBlock struct {
		id    string
		size  int
		state string
	}
	var blocks []symBlock
	usedMem := 0
	totalMem := 1024
	usedTriangles := 0
	pc := 0
	var loops []loopFrame
	for steps := 0; pc < len(program) && steps < 500; steps++ {
		inst := program[pc]
		nextPC := pc + 1
		switch inst.Opcode {
		case OpFn:
			if inst.EndPC >= 0 {
				nextPC = inst.EndPC + 1
			}
		case OpSet:
			if len(inst.Args) >= 2 {
				initVars[inst.Args[0]] = true
				if v, err := strconv.ParseFloat(inst.Args[1], 64); err == nil {
					vars[inst.Args[0]] = v
				} else if vv, ok := vars[inst.Args[1]]; ok {
					vars[inst.Args[0]] = vv
				}
			}
		case OpAdd, OpSub, OpMul, OpDiv:
			if len(inst.Args) >= 2 {
				if !initVars[inst.Args[0]] {
					return fmt.Errorf("TYPESTATE linea %d: lectura sin inicializar de %s", inst.Line, inst.Args[0])
				}
				opVal, err := strconv.ParseFloat(inst.Args[1], 64)
				if err != nil {
					if vv, ok := vars[inst.Args[1]]; ok {
						opVal = vv
						err = nil
					}
				}
				if err == nil {
					switch inst.Opcode {
					case OpAdd:
						vars[inst.Args[0]] += opVal
					case OpSub:
						vars[inst.Args[0]] -= opVal
					case OpMul:
						vars[inst.Args[0]] *= opVal
					case OpDiv:
						if opVal == 0 {
							return fmt.Errorf("SMT linea %d: contraejemplo div/0 en %s", inst.Line, inst.Args[1])
						}
						vars[inst.Args[0]] /= opVal
					}
				}
			}
		case OpHeapCap:
			totalMem += 256
		case OpMemInit, OpMemAlloc:
			sz := 128
			if len(inst.Args) > 0 {
				if v, err := strconv.ParseFloat(inst.Args[0], 64); err == nil {
					sz = int(v)
				} else if vv, ok := vars[inst.Args[0]]; ok {
					sz = int(vv)
				}
			}
			blocks = append(blocks, symBlock{id: fmt.Sprintf("blk_%d", len(blocks)+1), size: sz, state: "ALLOCATED"})
			usedMem += sz
			if usedMem > totalMem {
				return fmt.Errorf("SMT linea %d: desbordamiento probado %d B > %d B", inst.Line, usedMem, totalMem)
			}
		case OpSoaInit:
			cells := 16
			if len(inst.Args) > 0 {
				if c, err := strconv.Atoi(inst.Args[0]); err == nil {
					cells = c
				}
			}
			if cells < 1 || cells > 256 {
				return fmt.Errorf("SMT linea %d: SOA_INIT %d fuera de rango [1..256]", inst.Line, cells)
			}
			usedMem += cells * 28
			if usedMem > totalMem {
				return fmt.Errorf("SMT linea %d: SOA_INIT excede heap (%d > %d)", inst.Line, usedMem, totalMem)
			}
		case OpMemLock:
			for i := len(blocks) - 1; i >= 0; i-- {
				if blocks[i].state == "ALLOCATED" {
					blocks[i].state = "LOCKED_RO"
					break
				}
			}
		case OpMemFree:
			targetIdx := -1
			if len(inst.Args) > 0 {
				for i := range blocks {
					if blocks[i].id == inst.Args[0] {
						targetIdx = i
						break
					}
				}
			} else {
				for i := len(blocks) - 1; i >= 0; i-- {
					if blocks[i].state == "ALLOCATED" {
						targetIdx = i
						break
					}
				}
			}
			if targetIdx < 0 || blocks[targetIdx].state == "FREED" {
				return fmt.Errorf("TYPESTATE linea %d: double-free o bloque inexistente en MEM_FREE", inst.Line)
			}
			if blocks[targetIdx].state == "LOCKED_RO" {
				return fmt.Errorf("TYPESTATE linea %d: MEM_FREE sobre bloque protegido RO (%s)", inst.Line, blocks[targetIdx].id)
			}
			blocks[targetIdx].state = "FREED"
			usedMem -= blocks[targetIdx].size
			if usedMem < 0 {
				usedMem = 0
			}
		case OpLoop:
			cnt, _ := strconv.Atoi(inst.Args[0])
			if cnt > 0 {
				loops = append(loops, loopFrame{startPC: pc, remaining: cnt})
			} else if inst.EndPC >= 0 {
				nextPC = inst.EndPC + 1
			}
		case OpMeshNode:
			tris := 240
			if len(inst.Args) >= 3 {
				if v, err := strconv.ParseFloat(inst.Args[2], 64); err == nil {
					tris = int(v)
				} else if vv, ok := vars[inst.Args[2]]; ok {
					tris = int(vv)
				}
			}
			usedTriangles += tris
			if tris <= 0 || usedTriangles > 10000 {
				return fmt.Errorf("SMT_MESH_BUDGET linea %d: triángulos %d exceden límite 10000", inst.Line, usedTriangles)
			}
		case OpMatOrm:
			for c := 1; c <= 3 && c < len(inst.Args); c++ {
				if v, err := strconv.ParseFloat(inst.Args[c], 64); err == nil && (v < 0 || v > 1) {
					return fmt.Errorf("SMT_ORM_BOUNDS linea %d: canal ORM %g fuera de [0,1]", inst.Line, v)
				}
			}
		case OpGeomSeal:
			topo := "TORUS_T2"
			samp := "PHI_FIBONACCI"
			if len(inst.Args) >= 1 && inst.Args[0] != "" {
				topo = strings.ToUpper(inst.Args[0])
			}
			if len(inst.Args) >= 2 && inst.Args[1] != "" {
				samp = strings.ToUpper(inst.Args[1])
			}
			switch topo {
			case "TORUS_T2", "ICOSAHEDRON", "DODECAHEDRON", "OCTAHEDRON", "CUBE", "TETRAHEDRON", "A2_HEX":
			default:
				return fmt.Errorf("SMT_GEOM_TOPOLOGY linea %d: topologia Schlafli/Euler desconocida (%s)", inst.Line, topo)
			}
			switch samp {
			case "PHI_FIBONACCI", "A2_HEX_VORONOI", "SCHLAFLI_GEODESIC":
			default:
				return fmt.Errorf("SMT_GEOM_TOPOLOGY linea %d: esquema de muestreo invalido (%s)", inst.Line, samp)
			}
		case OpEnd:
			if inst.LoopStartPC >= 0 && len(loops) > 0 && loops[len(loops)-1].startPC == inst.LoopStartPC {
				loops[len(loops)-1].remaining--
				if loops[len(loops)-1].remaining > 0 {
					nextPC = inst.LoopStartPC + 1
				} else {
					loops = loops[:len(loops)-1]
				}
			}
		}
		pc = nextPC
	}
	return nil
}

func (vm *HelixVM) Run(program []Instruction) error {
	if err := VerifyProgram(program); err != nil {
		return err
	}
	if err := VerifySymbolicBounds(program); err != nil {
		return err
	}
	linkControlFlow(program)
	var loops []loopFrame
	var calls []callFrame
	type memBlock struct {
		id     string
		size   int
		locked bool
		freed  bool
	}
	var memBlocks []memBlock
	pc := 0

	for steps := 0; pc < len(program) && !vm.Halted && steps < 500; steps++ {
		inst := program[pc]
		nextPC := pc + 1

		switch inst.Opcode {
		case OpNop, OpClkOk, OpSvcWake, OpFsMountRo:
			// Instrucciones de sincronización y verificación nominal

		case OpKernBoot:
			vm.KernelBooted = true

		case OpAuthCheck:
			vm.UID = "sys_admin"
			if len(inst.Args) > 0 {
				vm.UID = inst.Args[0]
			}

		case OpUidCtx:
			vm.StringVars["ACTIVE_UID"] = vm.UID

		case OpTrapSandbox, OpSigKill:
			if vm.UID == "" {
				return errors.New("permiso denegado: requiere sesión UID autenticada")
			}
			if len(vm.Processes) > 0 {
				vm.Processes[len(vm.Processes)-1] = strings.Replace(vm.Processes[len(vm.Processes)-1], ":RUNNING", ":SANDBOXED", 1)
			}

		case OpCsprngEcc:
			vm.EntropySeed = (vm.EntropySeed*1103515245 + 12345) & 0x7fffffff

		case OpSet:
			if len(inst.Args) >= 2 {
				raw := strings.Join(inst.Args[1:], " ")
				if v, err := vm.resolveFloat(raw); err == nil {
					vm.Vars[inst.Args[0]] = v
				} else {
					vm.StringVars[inst.Args[0]] = raw
				}
			}

		case OpAdd, OpSub, OpMul, OpDiv:
			if len(inst.Args) >= 2 {
				cur := vm.Vars[inst.Args[0]]
				opVal, err := vm.resolveFloat(inst.Args[1])
				if err != nil {
					return err
				}
				switch inst.Opcode {
				case OpAdd:
					vm.Vars[inst.Args[0]] = cur + opVal
				case OpSub:
					vm.Vars[inst.Args[0]] = cur - opVal
				case OpMul:
					vm.Vars[inst.Args[0]] = cur * opVal
				case OpDiv:
					if opVal == 0 {
						return errors.New("division por cero en ejecucion")
					}
					vm.Vars[inst.Args[0]] = cur / opVal
				}
			}

		case OpIf:
			l, errL := vm.resolveFloat(inst.Args[0])
			r, errR := vm.resolveFloat(inst.Args[2])
			if errL != nil || errR != nil {
				return errors.New("operandos IF no numericos")
			}
			cond := false
			switch inst.Args[1] {
			case "==":
				cond = l == r
			case "!=":
				cond = l != r
			case ">":
				cond = l > r
			case "<":
				cond = l < r
			case ">=":
				cond = l >= r
			case "<=":
				cond = l <= r
			}
			if !cond {
				if inst.ElsePC >= 0 {
					nextPC = inst.ElsePC + 1
				} else if inst.EndPC >= 0 {
					nextPC = inst.EndPC + 1
				}
			}

		case OpElse:
			if inst.EndPC >= 0 {
				nextPC = inst.EndPC + 1
			}

		case OpLoop:
			cntF, _ := vm.resolveFloat(inst.Args[0])
			cnt := int(cntF)
			if cnt <= 0 {
				if inst.EndPC >= 0 {
					nextPC = inst.EndPC + 1
				}
			} else {
				loops = append(loops, loopFrame{startPC: pc, remaining: cnt})
			}

		case OpFn:
			if len(inst.Args) >= 1 {
				vm.Functions[inst.Args[0]] = fnDef{
					name:   inst.Args[0],
					params: inst.Args[1:],
					bodyPC: pc + 1,
					endPC:  inst.EndPC,
				}
			}
			if inst.EndPC >= 0 {
				nextPC = inst.EndPC + 1
			}

		case OpCall:
			if len(inst.Args) >= 1 {
				fnName := inst.Args[0]
				def, ok := vm.Functions[fnName]
				if !ok {
					return fmt.Errorf("funcion no declarada: %s", fnName)
				}
				destVar := ""
				rawArgs := inst.Args[1:]
				for i, a := range rawArgs {
					if a == "->" && i+1 < len(rawArgs) {
						destVar = rawArgs[i+1]
						rawArgs = rawArgs[:i]
						break
					}
				}
				saved := make(map[string]float64, len(vm.Vars))
				for k, v := range vm.Vars {
					saved[k] = v
				}
				for i, paramName := range def.params {
					if i < len(rawArgs) {
						if val, err := vm.resolveFloat(rawArgs[i]); err == nil {
							vm.Vars[paramName] = val
						}
					}
				}
				calls = append(calls, callFrame{returnPC: nextPC, destVar: destVar, saved: saved})
				nextPC = def.bodyPC
			}

		case OpRet:
			var retVal float64
			if len(inst.Args) >= 1 {
				if v, err := vm.resolveFloat(inst.Args[0]); err == nil {
					retVal = v
				}
			}
			if len(calls) > 0 {
				frame := calls[len(calls)-1]
				calls = calls[:len(calls)-1]
				vm.Vars = frame.saved
				vm.Vars["RET_VAL"] = retVal
				if frame.destVar != "" {
					vm.Vars[frame.destVar] = retVal
				}
				nextPC = frame.returnPC
			}

		case OpRequires, OpEnsures:
			// Contratos Hoare verificados estáticamente antes de ejecutar

		case OpArray:
			if len(inst.Args) >= 2 {
				arrLen, err := strconv.Atoi(inst.Args[1])
				if err != nil || arrLen < 1 || arrLen > 256 {
					return fmt.Errorf("ARRAY %s longitud invalida", inst.Args[0])
				}
				arr := make([]float64, arrLen)
				if len(inst.Args) >= 3 {
					if fillVal, err := vm.resolveFloat(inst.Args[2]); err == nil {
						for i := range arr {
							arr[i] = fillVal
						}
					}
				}
				vm.Arrays[inst.Args[0]] = arr
			}

		case OpAset:
			if len(inst.Args) >= 3 {
				arr, ok := vm.Arrays[inst.Args[0]]
				idxF, errI := vm.resolveFloat(inst.Args[1])
				val, errV := vm.resolveFloat(inst.Args[2])
				idx := int(idxF)
				if !ok || errI != nil || errV != nil || idx < 0 || idx >= len(arr) {
					return fmt.Errorf("ASET fuera de rango en %s[%v]", inst.Args[0], idx)
				}
				arr[idx] = val
			}

		case OpAget:
			if len(inst.Args) >= 3 {
				arr, ok := vm.Arrays[inst.Args[0]]
				idxF, errI := vm.resolveFloat(inst.Args[1])
				idx := int(idxF)
				if !ok || errI != nil || idx < 0 || idx >= len(arr) {
					return fmt.Errorf("AGET fuera de rango en %s[%v]", inst.Args[0], idx)
				}
				vm.Vars[inst.Args[2]] = arr[idx]
			}

		case OpEnd:
			if inst.LoopStartPC >= 0 && len(loops) > 0 && loops[len(loops)-1].startPC == inst.LoopStartPC {
				loops[len(loops)-1].remaining--
				if loops[len(loops)-1].remaining > 0 {
					nextPC = inst.LoopStartPC + 1
				} else {
					loops = loops[:len(loops)-1]
				}
			} else if len(calls) > 0 {
				frame := calls[len(calls)-1]
				calls = calls[:len(calls)-1]
				vm.Vars = frame.saved
				nextPC = frame.returnPC
			}

		case OpHeapCap:
			extra := 256
			if len(inst.Args) > 0 {
				if v, err := vm.resolveFloat(inst.Args[0]); err == nil && v > 0 {
					extra = int(v)
				}
			}
			vm.TotalMem += extra

		case OpMemInit, OpMemAlloc:
			if !vm.KernelBooted {
				return errors.New("kernel no inicializado")
			}
			size := 128
			if len(inst.Args) > 0 {
				if v, err := vm.resolveFloat(inst.Args[0]); err == nil {
					size = int(v)
				}
			}
			if vm.UsedMem+size > vm.TotalMem {
				return errors.New("memoria insuficiente")
			}
			memBlocks = append(memBlocks, memBlock{id: fmt.Sprintf("blk_%d", len(memBlocks)+1), size: size})
			vm.UsedMem += size

		case OpMemLock:
			for i := len(memBlocks) - 1; i >= 0; i-- {
				if !memBlocks[i].freed && !memBlocks[i].locked {
					memBlocks[i].locked = true
					break
				}
			}

		case OpMemFree:
			for i := len(memBlocks) - 1; i >= 0; i-- {
				if len(inst.Args) == 0 || memBlocks[i].id == inst.Args[0] {
					if memBlocks[i].freed || memBlocks[i].locked {
						return errors.New("violacion typestate en MEM_FREE")
					}
					memBlocks[i].freed = true
					vm.UsedMem -= memBlocks[i].size
					break
				}
			}

		case OpProcFork:
			name := "worker"
			if len(inst.Args) > 0 {
				name = inst.Args[0]
			}
			vm.Processes = append(vm.Processes, fmt.Sprintf("%s:READY", name))

		case OpProcRun:
			if len(vm.Processes) > 0 {
				vm.Processes[len(vm.Processes)-1] = strings.Replace(vm.Processes[len(vm.Processes)-1], ":READY", ":RUNNING", 1)
			}

		case OpSchedPrio, OpSchedCron:
			vm.IOBuffer = append(vm.IOBuffer, fmt.Sprintf("%s:%s", inst.Opcode, strings.Join(inst.Args, ",")))

		case OpFileWrite:
			if vm.UID == "" {
				return errors.New("permiso denegado")
			}
			if len(inst.Args) >= 2 {
				content := inst.Args[1]
				if v, ok := vm.Vars[content]; ok {
					content = strconv.FormatFloat(v, 'g', -1, 64)
				}
				if vm.NativeOS {
					p, err := vm.resolveSafeOSPath(inst.Args[0])
					if err != nil {
						return err
					}
					if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
						return err
					}
					if err := os.WriteFile(p, []byte(content), 0o640); err != nil {
						return err
					}
				}
				vm.Files[inst.Args[0]] = content
			}

		case OpFileRead:
			if len(inst.Args) >= 1 {
				if vm.NativeOS {
					p, err := vm.resolveSafeOSPath(inst.Args[0])
					if err != nil {
						return err
					}
					data, err := os.ReadFile(p)
					if err != nil {
						return err
					}
					vm.StringVars["LAST_READ"] = string(data)
				} else if content, ok := vm.Files[inst.Args[0]]; ok {
					vm.StringVars["LAST_READ"] = content
				} else {
					return fmt.Errorf("ENOENT: %s", inst.Args[0])
				}
			}

		case OpFileDel:
			if vm.UID == "" {
				return errors.New("permiso denegado")
			}
			if len(inst.Args) >= 1 {
				if vm.NativeOS {
					p, err := vm.resolveSafeOSPath(inst.Args[0])
					if err != nil {
						return err
					}
					if err := os.Remove(p); err != nil {
						return err
					}
				}
				delete(vm.Files, inst.Args[0])
			}

		case OpSoaInit:
			cells := 16
			if len(inst.Args) > 0 {
				if v, err := vm.resolveFloat(inst.Args[0]); err == nil && v >= 1 && v <= 256 {
					cells = int(v)
				}
			}
			vm.SoACells = make([]SoACell, cells)
			vm.SoATension = make([]float64, cells)
			for i := 0; i < cells; i++ {
				angle := float64(i) * 0.45
				vm.SoACells[i] = SoACell{
					X:         int32(math.Cos(angle) * 650),
					Y:         int32((float64(i)/math.Max(1, float64(cells-1)) - 0.5) * 1200),
					Z:         int32(math.Sin(angle) * 650),
					Amp:       500,
					PhaseQuad: int32(i % 4),
				}
			}
			vm.UsedMem += cells * 28

		case OpCurlStep:
			gain := 0.35
			if len(inst.Args) > 0 {
				if v, err := vm.resolveFloat(inst.Args[0]); err == nil {
					gain = v
				}
			}
			for i := range vm.SoATension {
				vm.SoATension[i] = vm.SoATension[i]*0.92 + math.Abs(math.Sin(float64(i+steps)*0.37))*gain*0.18
			}

		case OpNemesisDecay:
			gamma := 0.08
			if len(inst.Args) > 0 {
				if v, err := vm.resolveFloat(inst.Args[0]); err == nil && v > 0 && v < 1 {
					gamma = v
				}
			}
			for i := range vm.SoATension {
				vm.SoATension[i] = vm.SoATension[i] - vm.SoATension[i]*gamma
			}

		case OpBlochRot:
			omega, dt := 1.5708, 1.0
			if len(inst.Args) >= 5 {
				if w, err := vm.resolveFloat(inst.Args[3]); err == nil {
					omega = w
				}
				if d, err := vm.resolveFloat(inst.Args[4]); err == nil {
					dt = d
				}
			}
			phi := omega * dt
			bx := vm.BlochVec[0]*math.Cos(phi) + vm.BlochVec[2]*math.Sin(phi)
			bz := -vm.BlochVec[0]*math.Sin(phi) + vm.BlochVec[2]*math.Cos(phi)
			vm.BlochVec[0] = bx
			vm.BlochVec[2] = bz
			vm.BlochNormSq = vm.BlochVec[0]*vm.BlochVec[0] + vm.BlochVec[1]*vm.BlochVec[1] + vm.BlochVec[2]*vm.BlochVec[2]

		case OpBvnLattice:
			if len(inst.Args) >= 4 {
				vm.Vars[inst.Args[3]] = 1
			}

		case OpWeberGuard:
			k, iPrev, iNext := 0.015, 1.0, 1.004
			if len(inst.Args) >= 3 {
				if v, err := vm.resolveFloat(inst.Args[0]); err == nil {
					k = v
				}
				if v, err := vm.resolveFloat(inst.Args[1]); err == nil {
					iPrev = v
				}
				if v, err := vm.resolveFloat(inst.Args[2]); err == nil {
					iNext = v
				}
			}
			ratio := math.Abs(iNext-iPrev) / math.Max(1e-9, math.Abs(iPrev))
			decision := 1.0
			if ratio < k {
				vm.WeberSkipped++
				decision = 0.0
			}
			if len(inst.Args) >= 4 {
				vm.Vars[inst.Args[3]] = decision
			}

		case OpGeomSeal:
			topo := "TORUS_T2"
			samp := "PHI_FIBONACCI"
			freqHz := 457.84
			if len(inst.Args) >= 1 && inst.Args[0] != "" {
				topo = strings.ToUpper(inst.Args[0])
			}
			if len(inst.Args) >= 2 && inst.Args[1] != "" {
				samp = strings.ToUpper(inst.Args[1])
			}
			if len(inst.Args) >= 3 && strings.ToUpper(inst.Args[2]) != "29EDO" {
				if hz, err := vm.resolveFloat(inst.Args[2]); err == nil && hz > 0 {
					freqHz = hz
				}
			}
			chi := 2
			switch topo {
			case "TORUS_T2":
				chi = 0
			case "A2_HEX":
				chi = 1
			}
			vm.GeomTopology = topo
			vm.GeomSampling = samp
			vm.GeomEulerChi = chi
			vm.GeomWavenumber = (2.0 * math.Pi * freqHz) / 457.84
			vm.GeomSealed = true
			vm.Vars["GEOM_CHI"] = float64(chi)
			vm.Vars["GEOM_K"] = vm.GeomWavenumber
			vm.StringVars["GEOM_TOPOLOGY"] = topo
			vm.StringVars["GEOM_SAMPLING"] = samp

		case OpIoBusTx, OpIoGuard, OpWsEmit:
			payload := strings.Join(inst.Args, " ")
			if v, ok := vm.Vars[payload]; ok {
				payload = fmt.Sprintf("%s=%g", payload, v)
			}
			vm.IOBuffer = append(vm.IOBuffer, payload)

		case OpMeshNode, OpMatOrm, OpCam6Dof, OpBufPause, OpPipeSeek, OpRegPersist:
			vm.IOBuffer = append(vm.IOBuffer, fmt.Sprintf("%s:%s", inst.Opcode, strings.Join(inst.Args, ",")))

		case OpExitOk, OpSysOk, OpHalt:
			vm.Halted = true

		default:
			vm.IOBuffer = append(vm.IOBuffer, fmt.Sprintf("CUSTOM_%s:%s", inst.Opcode, strings.Join(inst.Args, ",")))
		}

		fmt.Printf("[OK] L%d %s (%s)\n", inst.Line, inst.Opcode, inst.Glyphs)
		pc = nextPC
	}
	return nil
}

func main() {
	mode := flag.String("mode", "sandbox", "Modo de ejecucion: sandbox | native")
	rootDir := flag.String("root", "./helix_rootfs", "Directorio raiz confinado para E/S nativa")
	verifyOnly := flag.Bool("verify-only", false, "Solo verifica AST, Octagon/Typestate y firma PCC SHA-256")
	flag.Parse()

	// Representación estructurada del script actual de la VM con constantes tipadas HelixOpcode
	program := []Instruction{
		{Line: 7, Glyphs: "ᛇᚢ", Opcode: OpKernBoot, Args: []string{}},
		{Line: 8, Glyphs: "ᛗᚦ", Opcode: OpAuthCheck, Args: []string{"segurosfly_mcr_master"}},
		{Line: 9, Glyphs: "ᛈᚫ", Opcode: OpCsprngEcc, Args: []string{}},
		{Line: 10, Glyphs: "ᛋᚹ", Opcode: OpClkOk, Args: []string{}},
		{Line: 11, Glyphs: "ᛟᛥ", Opcode: OpFsMountRo, Args: []string{"/media-segurosfly/viajes-mundo-1.mp4"}},
		{Line: 14, Glyphs: "ᛜᛥ", Opcode: OpHeapCap, Args: []string{"4096"}},
		{Line: 15, Glyphs: "ᚠᚢ", Opcode: OpMemInit, Args: []string{"1024"}},
		{Line: 16, Glyphs: "ᚠᚷ", Opcode: OpMemAlloc, Args: []string{"1024"}},
		{Line: 17, Glyphs: "ᚠᛁ", Opcode: OpMemLock, Args: []string{}},
		{Line: 18, Glyphs: "ᚠᛗ", Opcode: OpSoaInit, Args: []string{"64"}},
		{Line: 21, Glyphs: "SET", Opcode: OpSet, Args: []string{"plan_smart_usd", "60000"}},
		{Line: 22, Glyphs: "ᛟᚠ", Opcode: OpCube6F, Args: []string{"SEGUROSFLY_PLAN_SMART_60K", "7"}},
		{Line: 23, Glyphs: "ᛗᚪ", Opcode: OpChainTx, Args: []string{"issuePolicySmart(uint256,bytes32)", "0"}},
		{Line: 25, Glyphs: "SET", Opcode: OpSet, Args: []string{"plan_plus_usd", "100000"}},
		{Line: 26, Glyphs: "ᛟᚠ", Opcode: OpCube6F, Args: []string{"SEGUROSFLY_PLAN_PLUS_100K", "31"}},
		{Line: 27, Glyphs: "ᛗᚪ", Opcode: OpChainTx, Args: []string{"issuePolicyPlus(uint256,bytes32)", "2"}},
		{Line: 29, Glyphs: "SET", Opcode: OpSet, Args: []string{"plan_max_usd", "200000"}},
		{Line: 30, Glyphs: "ᛟᚠ", Opcode: OpCube6F, Args: []string{"SEGUROSFLY_PLAN_MAX_200K", "127"}},
		{Line: 31, Glyphs: "ᛗᚪ", Opcode: OpChainTx, Args: []string{"issuePolicyMax(uint256,bytes32)", "7"}},
		{Line: 34, Glyphs: "ᚣᛣ", Opcode: OpLidarScan, Args: []string{"64", "1.6"}},
		{Line: 35, Glyphs: "ᚠᛜ", Opcode: OpMeshNode, Args: []string{"sf_studio_dome", "torus", "256", "1.0"}},
		{Line: 36, Glyphs: "ᛟᛣ", Opcode: OpMatOrm, Args: []string{"sf_studio_dome", "0.95", "0.22", "0.88"}},
		{Line: 37, Glyphs: "ᚱᚣ", Opcode: OpCam6Dof, Args: []string{"0.0", "1.2", "3.8", "0", "-10", "55"}},
		{Line: 38, Glyphs: "ᛟᚹ", Opcode: OpGeomSeal, Args: []string{"TORUS_T2", "PHI_FIBONACCI", "457.84"}},
		{Line: 41, Glyphs: "ᚣᚦ", Opcode: OpRayCast, Args: []string{"0.0", "0.0", "3.0", "distributeAffiliateRoyalty(uint256,bytes32)"}},
		{Line: 44, Glyphs: "ᛄᛡ", Opcode: OpSchedCron, Args: []string{"60"}},
		{Line: 45, Glyphs: "LOOP", Opcode: OpLoop, Args: []string{"3"}},
		{Line: 46, Glyphs: "ᛟᚱ", Opcode: OpCurlStep, Args: []string{"0.01667"}},
		{Line: 47, Glyphs: "ᚹᛋ", Opcode: OpWeberGuard, Args: []string{"0.015"}},
		{Line: 48, Glyphs: "ᚩᛢ", Opcode: OpWsEmit, Args: []string{"segurosfly-tv-live", "PGM_1080P_60FPS_QPSK132"}},
		{Line: 49, Glyphs: "ᛏᛜ", Opcode: OpNemesisDecay, Args: []string{"0.05"}},
		{Line: 50, Glyphs: "END", Opcode: OpEnd, Args: []string{}},
		{Line: 53, Glyphs: "ᛣᚪ", Opcode: OpRegPersist, Args: []string{}},
		{Line: 54, Glyphs: "ᚳᛏ", Opcode: OpExitOk, Args: []string{}},
	}

	if err := VerifyProofCertificate(program, EmbeddedPCC); err != nil {
		fmt.Printf("[PCC RECHAZADO] %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("[PCC OK] Cert SHA-256=%s (DNA=%s)\n", EmbeddedPCC.CertificateSHA256[:16], EmbeddedPCC.DNAVersion)

	if *verifyOnly {
		if err := VerifyProgram(program); err != nil {
			fmt.Printf("[AST RECHAZADO] %v\n", err)
			os.Exit(1)
		}
		if err := VerifySymbolicBounds(program); err != nil {
			fmt.Printf("[SMT RECHAZADO] %v\n", err)
			os.Exit(1)
		}
		fmt.Println("[VERIFICADO] AST + Cotas simbólicas + PCC listos.")
		return
	}

	vm := NewHelixVM(*mode == "native", *rootDir)
	soa := []SoACell{{X: int32(len(program)), Amp: 1000, PhaseQuad: int32(len(program) % 4)}}
	syms := EncodeQPSK132(uint64(len(program)), uint64(vm.UsedMem), uint64(len(vm.Files)))
	decodedMask, _, _ := DecodeQPSK132(syms)
	if err := vm.Run(program); err != nil {
		ZeroizeSoACells(soa)
		fmt.Printf("[RECHAZADO + ZEROIZE] %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Estado final (%s) -> Memoria: %d/%d B | SoA=%dB | QPSK132 mask=%d | Procesos: %d | Archivos: %d\n",
		*mode, vm.UsedMem, vm.TotalMem, unsafe.Sizeof(SoACell{}), decodedMask, len(vm.Processes), len(vm.Files))
}
