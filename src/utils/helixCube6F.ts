import { RUNES } from '../data/runes';
import { sha256Hex } from './helixPcc';
import { packToSoABuffer, SoAHolographicBuffer, Z4Symbol } from './helixSignal';

export type CubeFaceIndex = 0 | 1 | 2 | 3 | 4 | 5;

export const CUBE_FACE_NAMES: Record<CubeFaceIndex, string> = {
  0: 'IDENTITY_P33_TOKEN',   // Cara 0: Soberanía por dígito / primo P33 / Gödel
  1: 'MATTER_LIDAR_SOA',     // Cara 1: Coordenadas 3D / Nube LiDAR / Cauchy
  2: 'RAYCAST_INTERACTION',  // Cara 2: Colisión espacial 3D sobre lienzo
  3: 'SOLIDITY_BLOOD_TX',    // Cara 3: Smart Contract ABI / Micro-pagos y regalías
  4: 'SMT_TRUTH_PROOF',      // Cara 4: Invariantes formales y estado PCC
  5: 'IPFS_IMMUTABLE_CID',   // Cara 5: Persistencia SHA-256 / Arweave / .galdr.json
};

export interface Cube6FState {
  id: string;
  /** 6 caras internas, cada una con una máscara exacta de 33 bits (0..32 -> primos P33) */
  faces33: [bigint, bigint, bigint, bigint, bigint, bigint];
  /** 99 símbolos QPSK Z4 (198 bits = 6 caras × 33 bits) */
  qpsk99Symbols: Z4Symbol[];
  /** 25 bytes contiguos empaquetados (Zero-GC) */
  packed25Bytes: Uint8Array;
  /** Tokenización atómica: lista de primos P33 soberanos activos en la Cara 0 */
  atomicPrimeTokens: number[];
  /** Producto de Gödel de los tokens soberanos */
  godelSignature: string;
  /** Último impacto de Raycasting 3D */
  lastRaycastHit: {
    hit: boolean;
    slotIndex: number;
    distance: number;
    point3D: [number, number, number];
  } | null;
  /** Última transacción de Smart Contract disparada por el cubo */
  lastSolidityCall: {
    contractMethod: string;
    abiSelectorHex: string;
    royaltyTokenUnits: bigint;
    txPayloadHex: string;
  } | null;
  /** Hash inmutable SHA-256 estilo IPFS/CIDv1 del cubo completo */
  immutableCidSha256: string;
}

const MASK_33 = (1n << 33n) - 1n;

export function createCube6F(
  id: string,
  initialFaces: [bigint, bigint, bigint, bigint, bigint, bigint] = [0n, 0n, 0n, 0n, 0n, 0n],
): Cube6FState {
  const faces33: [bigint, bigint, bigint, bigint, bigint, bigint] = [
    initialFaces[0] & MASK_33,
    initialFaces[1] & MASK_33,
    initialFaces[2] & MASK_33,
    initialFaces[3] & MASK_33,
    initialFaces[4] & MASK_33,
    initialFaces[5] & MASK_33,
  ];
  return syncCube6F(id, faces33, null, null);
}

export function setCubeFaceBit33(
  cube: Cube6FState,
  face: CubeFaceIndex,
  bitIndex0to32: number,
  active: boolean,
): Cube6FState {
  if (bitIndex0to32 < 0 || bitIndex0to32 > 32) return cube;
  const nextFaces: [bigint, bigint, bigint, bigint, bigint, bigint] = [...cube.faces33];
  const bitMask = 1n << BigInt(bitIndex0to32);
  nextFaces[face] = active ? nextFaces[face] | bitMask : nextFaces[face] & ~bitMask;
  return syncCube6F(cube.id, nextFaces, cube.lastRaycastHit, cube.lastSolidityCall);
}

function syncCube6F(
  id: string,
  faces33: [bigint, bigint, bigint, bigint, bigint, bigint],
  lastRaycastHit: Cube6FState['lastRaycastHit'],
  lastSolidityCall: Cube6FState['lastSolidityCall'],
): Cube6FState {
  const bits = new Uint8Array(198);
  for (let f = 0; f < 6; f++) {
    const val = faces33[f] & MASK_33;
    for (let b = 0; b < 33; b++) {
      bits[f * 33 + b] = Number((val >> BigInt(b)) & 1n);
    }
  }

  const qpsk99Symbols: Z4Symbol[] = [];
  for (let i = 0; i < 198; i += 2) {
    qpsk99Symbols.push(((bits[i] << 1) | bits[i + 1]) as Z4Symbol);
  }

  const packed25Bytes = new Uint8Array(25);
  for (let i = 0; i < 198; i++) {
    if (bits[i] === 1) {
      packed25Bytes[i >> 3] |= 1 << (i & 7);
    }
  }

  // Cara 0: Soberanía por dígito / primo P33
  const atomicPrimeTokens: number[] = [];
  let godelProd = 1n;
  for (let b = 0; b < 33; b++) {
    if (((faces33[0] >> BigInt(b)) & 1n) === 1n) {
      const prime = RUNES[b]?.prime ?? 2;
      atomicPrimeTokens.push(prime);
      godelProd *= BigInt(prime);
    }
  }

  const hexDump = Array.from(packed25Bytes)
    .map((b) => b.toString(16).padStart(2, '0'))
    .join('');

  const immutableCidSha256 = sha256Hex(`helix.cube6f.cid/v1|${id}|${hexDump}|${godelProd.toString()}`);

  return {
    id,
    faces33,
    qpsk99Symbols,
    packed25Bytes,
    atomicPrimeTokens,
    godelSignature: godelProd.toString(),
    lastRaycastHit,
    lastSolidityCall,
    immutableCidSha256,
  };
}

/**
 * Ingesta una nube de puntos LiDAR (x, y, z, intensidad) directo al búfer plano SoA
 * y sella la Cara 1 (MATTER_LIDAR_SOA) del cubo de 6 caras.
 */
export function ingestLidarPointsToCube(
  cube: Cube6FState,
  soa: SoAHolographicBuffer,
  points: { x: number; y: number; z: number; intensity: number }[],
): { cube: Cube6FState; ingestedCount: number } {
  const count = Math.min(soa.capacity, points.length);
  let face1Mask = cube.faces33[1];

  for (let i = 0; i < count; i++) {
    const pt = points[i];
    const quad = (i & 3) as Z4Symbol;
    packToSoABuffer(soa, i, pt.x, pt.y, pt.z, (i % 33) / 33, count > 0 ? i / count : 0, pt.intensity, quad);
    face1Mask |= 1n << BigInt(i % 33);
  }

  const nextFaces: [bigint, bigint, bigint, bigint, bigint, bigint] = [...cube.faces33];
  nextFaces[1] = face1Mask & MASK_33;

  return {
    cube: syncCube6F(cube.id, nextFaces, cube.lastRaycastHit, cube.lastSolidityCall),
    ingestedCount: count,
  };
}

/**
 * Raycasting 3D sobre la nube SoA + Disparo automático de Smart Contract Solidity
 * y anclaje en Cara 2 (Raycast), Cara 3 (Solidity) y Cara 5 (IPFS CID).
 */
export function raycastCubeAndTriggerSolidity(
  cube: Cube6FState,
  soa: SoAHolographicBuffer,
  rayOrigin: [number, number, number],
  rayDir: [number, number, number],
  hitRadius = 0.35,
  contractMethod = 'distributeRoyalty(uint256,bytes32)',
): Cube6FState {
  const len = Math.hypot(rayDir[0], rayDir[1], rayDir[2]) || 1;
  const dx = rayDir[0] / len;
  const dy = rayDir[1] / len;
  const dz = rayDir[2] / len;

  let bestSlot = -1;
  let bestDist = Infinity;

  for (let i = 0; i < soa.capacity; i++) {
    const px = soa.x[i] - rayOrigin[0];
    const py = soa.y[i] - rayOrigin[1];
    const pz = soa.z[i] - rayOrigin[2];
    const t = px * dx + py * dy + pz * dz;
    if (t < 0) continue;
    const cx = px - t * dx;
    const cy = py - t * dy;
    const cz = pz - t * dz;
    const perpDist = Math.hypot(cx, cy, cz);
    if (perpDist <= hitRadius && t < bestDist) {
      bestDist = t;
      bestSlot = i;
    }
  }

  if (bestSlot === -1) {
    return syncCube6F(
      cube.id,
      cube.faces33,
      { hit: false, slotIndex: -1, distance: -1, point3D: [0, 0, 0] },
      cube.lastSolidityCall,
    );
  }

  const primeBit = bestSlot % 33;
  const tokenPrime = BigInt(RUNES[primeBit]?.prime ?? 2);
  const selectorHex = '0x' + sha256Hex(contractMethod).slice(0, 8);
  const txPayloadHex =
    selectorHex +
    tokenPrime.toString(16).padStart(64, '0') +
    cube.immutableCidSha256;

  const nextFaces: [bigint, bigint, bigint, bigint, bigint, bigint] = [...cube.faces33];
  // Activa el bit soberano en Cara 0 (Token), Cara 2 (Raycast), Cara 3 (Solidity) y Cara 5 (IPFS)
  const bit = 1n << BigInt(primeBit);
  nextFaces[0] = (nextFaces[0] | bit) & MASK_33;
  nextFaces[2] = (nextFaces[2] | bit) & MASK_33;
  nextFaces[3] = (nextFaces[3] | bit) & MASK_33;
  nextFaces[5] = (nextFaces[5] | bit) & MASK_33;

  return syncCube6F(
    cube.id,
    nextFaces,
    {
      hit: true,
      slotIndex: bestSlot,
      distance: Number(bestDist.toFixed(4)),
      point3D: [soa.x[bestSlot], soa.y[bestSlot], soa.z[bestSlot]],
    },
    {
      contractMethod,
      abiSelectorHex: selectorHex,
      royaltyTokenUnits: tokenPrime,
      txPayloadHex,
    },
  );
}
