import { createCube6F, Cube6FState, setCubeFaceBit33 } from '../utils/helixCube6F';
import { sha256Hex } from '../utils/helixPcc';
import { makeRationalP33, mulRationalP33, RationalP33 } from '../utils/rationalP33';

export interface HelixRoyaltySplitP33 {
  creatorShareP33: RationalP33;
  sponsorShareP33: RationalP33;
  stationShareP33: RationalP33;
  ratePerMinuteUsdP33: RationalP33;
}

export interface SegurosFlyPlanCube {
  planId: 'sf-plan-smart' | 'sf-plan-plus' | 'sf-plan-max';
  title: string;
  coverageUsdP33: RationalP33;
  dailyRateUsdP33: RationalP33;
  underwriter: string;
  whatsappLine: string;
  emergencyLine: string;
  solidityMethod: string;
  merkleRootSha256: string;
  cube6F: Cube6FState;
}

export interface SegurosFlyChannelTrack {
  channelId: 'sf-matriz' | 'sf-schengen' | 'sf-vip';
  name: string;
  mediaPath: string;
  badge: string;
  primeIndex: number;
  merkleChunksSha256: string[];
  merkleRootSha256: string;
}

export const DEFAULT_HELIX_ROYALTY_SPLIT: HelixRoyaltySplitP33 = {
  creatorShareP33: makeRationalP33(50n, 100n),     // 50% exacto en P33
  sponsorShareP33: makeRationalP33(30n, 100n),     // 30% exacto en P33
  stationShareP33: makeRationalP33(20n, 100n),     // 20% exacto en P33
  ratePerMinuteUsdP33: makeRationalP33(250n, 100n), // $2.50/minuto exacto en P33
};

export function computeHelixMerkleRoot(chunks: string[]): string {
  if (chunks.length === 0) return sha256Hex('EMPTY_HELIX_MERKLE');
  let level = chunks.map((c) => sha256Hex(c));
  while (level.length > 1) {
    const next: string[] = [];
    for (let i = 0; i < level.length; i += 2) {
      const left = level[i];
      const right = level[i + 1] ?? left;
      next.push(sha256Hex(`${left}|${right}`));
    }
    level = next;
  }
  return level[0];
}

export function calculateEmissionRoyaltyP33(
  durationMinutes: bigint,
  split: HelixRoyaltySplitP33 = DEFAULT_HELIX_ROYALTY_SPLIT,
) {
  const gross = mulRationalP33(split.ratePerMinuteUsdP33, makeRationalP33(durationMinutes, 1n));
  return {
    grossUsd: gross,
    creatorUsd: mulRationalP33(gross, split.creatorShareP33),
    sponsorUsd: mulRationalP33(gross, split.sponsorShareP33),
    stationUsd: mulRationalP33(gross, split.stationShareP33),
  };
}

function buildPlanCube(
  planId: SegurosFlyPlanCube['planId'],
  title: string,
  coverageUsd: bigint,
  dailyCents: bigint,
  primeBits: number[],
  solidityMethod: string,
): SegurosFlyPlanCube {
  let cube = createCube6F(`CUBE_${planId.toUpperCase()}`);
  for (const bit of primeBits) {
    cube = setCubeFaceBit33(cube, 0, bit, true);
    cube = setCubeFaceBit33(cube, 3, bit, true);
    cube = setCubeFaceBit33(cube, 4, bit, true);
    cube = setCubeFaceBit33(cube, 5, bit, true);
  }
  const merkleRootSha256 = computeHelixMerkleRoot([
    planId,
    title,
    coverageUsd.toString(),
    solidityMethod,
    cube.immutableCidSha256,
  ]);
  return {
    planId,
    title,
    coverageUsdP33: makeRationalP33(coverageUsd, 1n),
    dailyRateUsdP33: makeRationalP33(dailyCents, 100n),
    underwriter: 'Koris General Insurance & Lloyds of London',
    whatsappLine: '+1 936 548 6775',
    emergencyLine: '+1 954 472 1895',
    solidityMethod,
    merkleRootSha256,
    cube6F: cube,
  };
}

export const SEGUROSFLY_PLAN_CUBES: SegurosFlyPlanCube[] = [
  buildPlanCube('sf-plan-smart', 'PLAN SMART // COBERTURA USD 60,000', 60000n, 99n, [0, 2, 7], 'issuePolicySmart(uint256,bytes32)'),
  buildPlanCube('sf-plan-plus', 'PLAN PLUS // COBERTURA USD 100,000 + eSIM + VIP', 100000n, 199n, [0, 2, 4, 7, 15], 'issuePolicyPlus(uint256,bytes32)'),
  buildPlanCube('sf-plan-max', 'PLAN MAX // COBERTURA TOTAL USD 200,000', 200000n, 299n, [0, 2, 4, 7, 15, 25, 32], 'issuePolicyMax(uint256,bytes32)'),
];

function buildChannelTrack(
  channelId: SegurosFlyChannelTrack['channelId'],
  name: string,
  mediaPath: string,
  badge: string,
  primeIndex: number,
): SegurosFlyChannelTrack {
  const chunks = [`${channelId}:header`, `${channelId}:${mediaPath}`, `${channelId}:${badge}`];
  return {
    channelId,
    name,
    mediaPath,
    badge,
    primeIndex,
    merkleChunksSha256: chunks.map((c) => sha256Hex(c)),
    merkleRootSha256: computeHelixMerkleRoot(chunks),
  };
}

export const SEGUROSFLY_CHANNEL_TRACKS: SegurosFlyChannelTrack[] = [
  buildChannelTrack('sf-matriz', 'SegurosFly TV // Señal Matriz 24/7', '/media-segurosfly/viajes-mundo-1.mp4', 'SEÑAL OFICIAL +190 PAÍSES', 0),
  buildChannelTrack('sf-schengen', 'Especial Europa & Requisito Schengen', '/media-segurosfly/viajes-mundo-1.mp4', 'SCHENGEN UNIÓN EUROPEA', 3),
  buildChannelTrack('sf-vip', 'Experiencia VIP // eSIM + Salas Priority Pass', '/media-segurosfly/viajes-mundo-2.mp4', 'VIP & eSIM GLOBAL', 5),
];
