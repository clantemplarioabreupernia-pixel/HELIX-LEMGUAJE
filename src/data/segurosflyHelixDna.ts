import { createCube6F, Cube6FState, setCubeFaceBit33 } from '../utils/helixCube6F';
import { makeRationalP33, RationalP33 } from '../utils/rationalP33';

export interface SegurosFlyPlanCube {
  planId: 'sf-plan-smart' | 'sf-plan-plus' | 'sf-plan-max';
  title: string;
  coverageUsdP33: RationalP33;
  dailyRateUsdP33: RationalP33;
  underwriter: string;
  whatsappLine: string;
  emergencyLine: string;
  solidityMethod: string;
  cube6F: Cube6FState;
}

export interface SegurosFlyChannelTrack {
  channelId: 'sf-matriz' | 'sf-schengen' | 'sf-vip';
  name: string;
  mediaPath: string;
  badge: string;
  primeIndex: number;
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
    cube = setCubeFaceBit33(cube, 0, bit, true); // Cara 0: Soberanía atómica P33
    cube = setCubeFaceBit33(cube, 3, bit, true); // Cara 3: Contrato Solidity activo
    cube = setCubeFaceBit33(cube, 4, bit, true); // Cara 4: Verificación SMT
    cube = setCubeFaceBit33(cube, 5, bit, true); // Cara 5: Anclaje IPFS CID
  }
  return {
    planId,
    title,
    coverageUsdP33: makeRationalP33(coverageUsd, 1n),
    dailyRateUsdP33: makeRationalP33(dailyCents, 100n),
    underwriter: 'Koris General Insurance & Lloyds of London',
    whatsappLine: '+1 936 548 6775',
    emergencyLine: '+1 954 472 1895',
    solidityMethod,
    cube6F: cube,
  };
}

export const SEGUROSFLY_PLAN_CUBES: SegurosFlyPlanCube[] = [
  buildPlanCube(
    'sf-plan-smart',
    'PLAN SMART // COBERTURA USD 60,000',
    60000n,
    99n, [0, 2, 7],
    'issuePolicySmart(uint256,bytes32)',
  ),
  buildPlanCube(
    'sf-plan-plus',
    'PLAN PLUS // COBERTURA USD 100,000 + eSIM + VIP',
    100000n,
    199n, [0, 2, 4, 7, 15],
    'issuePolicyPlus(uint256,bytes32)',
  ),
  buildPlanCube(
    'sf-plan-max',
    'PLAN MAX // COBERTURA TOTAL USD 200,000',
    200000n,
    299n, [0, 2, 4, 7, 15, 25, 32],
    'issuePolicyMax(uint256,bytes32)',
  ),
];

export const SEGUROSFLY_CHANNEL_TRACKS: SegurosFlyChannelTrack[] = [
  {
    channelId: 'sf-matriz',
    name: 'SegurosFly TV // Señal Matriz 24/7',
    mediaPath: '/media-segurosfly/viajes-mundo-1.mp4',
    badge: 'SEÑAL OFICIAL +190 PAÍSES',
    primeIndex: 0,
  },
  {
    channelId: 'sf-schengen',
    name: 'Especial Europa & Requisito Schengen',
    mediaPath: '/media-segurosfly/viajes-mundo-1.mp4',
    badge: 'SCHENGEN UNIÓN EUROPEA',
    primeIndex: 3,
  },
  {
    channelId: 'sf-vip',
    name: 'Experiencia VIP // eSIM + Salas Priority Pass',
    mediaPath: '/media-segurosfly/viajes-mundo-2.mp4',
    badge: 'VIP & eSIM GLOBAL',
    primeIndex: 5,
  },
];

