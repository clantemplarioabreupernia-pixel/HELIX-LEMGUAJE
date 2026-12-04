import { createCube6F, Cube6FState, setCubeFaceBit33 } from '../utils/helixCube6F';
import { sha256Hex } from '../utils/helixPcc';
import { makeRationalP33, mulRationalP33, RationalP33 } from '../utils/rationalP33';

export const AXIOM_FRAME_BUDGET_MS = 16.667;
export const WEBER_PERCEPTUAL_THRESHOLD_K = 0.045;
export const SEGUROSFLY_CHIME_FREQS_HZ = [1318.51, 1567.98, 2093.0] as const;

export interface SegurosFlyPlanCube {
  planId: 'sf-plan-smart' | 'sf-plan-plus' | 'sf-plan-max';
  title: string;
  coverageUsdP33: RationalP33;
  dailyRateUsdP33: RationalP33;
  solidityMethod: string;
  merkleRootSha256: string;
  cube6F: Cube6FState;
}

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

export function calculateEmissionRoyaltyP33(durationMinutes: bigint) {
  const gross = mulRationalP33(makeRationalP33(250n, 100n), makeRationalP33(durationMinutes, 1n));
  return {
    grossUsd: gross,
    creatorUsd: mulRationalP33(gross, makeRationalP33(50n, 100n)),
    sponsorUsd: mulRationalP33(gross, makeRationalP33(30n, 100n)),
    stationUsd: mulRationalP33(gross, makeRationalP33(20n, 100n)),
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
  return {
    planId,
    title,
    coverageUsdP33: makeRationalP33(coverageUsd, 1n),
    dailyRateUsdP33: makeRationalP33(dailyCents, 100n),
    solidityMethod,
    merkleRootSha256: computeHelixMerkleRoot([planId, title, coverageUsd.toString(), cube.immutableCidSha256]),
    cube6F: cube,
  };
}

export const SEGUROSFLY_PLAN_CUBES: SegurosFlyPlanCube[] = [
  buildPlanCube('sf-plan-smart', 'PLAN SMART // USD 60,000', 60000n, 99n, [0, 2, 7], 'issuePolicySmart(uint256,bytes32)'),
  buildPlanCube('sf-plan-plus', 'PLAN PLUS // USD 100,000 + eSIM + VIP', 100000n, 199n, [0, 2, 4, 7, 15], 'issuePolicyPlus(uint256,bytes32)'),
  buildPlanCube('sf-plan-max', 'PLAN MAX // USD 200,000', 200000n, 299n, [0, 2, 4, 7, 15, 25, 32], 'issuePolicyMax(uint256,bytes32)'),
];
