import {
  SEGUROSFLY_CHANNEL_TRACKS,
  SEGUROSFLY_PLAN_CUBES,
  SegurosFlyChannelTrack,
  SegurosFlyPlanCube,
} from '../data/segurosflyHelixDna';
import {
  ingestLidarPointsToCube,
  raycastCubeAndTriggerSolidity,
} from './helixCube6F';
import { evaluateGeomSeal, GeomSealReport } from './helixGeometry';
import { stepPauliSoAPhysics, createPauliSoAPhysicsState, PauliSoAPhysicsState } from './helixPhysics';
import {
  cauchyRefractiveIndex,
  createSoABuffer,
  encodeQpsk132Frame,
  passesWeberFechnerThreshold,
  Qpsk132Frame,
  SoAHolographicBuffer,
  stepKelvinVoigt,
} from './helixSignal';
import { formatRationalP33 } from './rationalP33';

export type TBarTransitionMode = 'CUT' | 'MIX' | 'DIP';

export interface SegurosFlyBroadcastState {
  onAir: boolean;
  frameCount: number;
  activeChannel: SegurosFlyChannelTrack;
  activePlan: SegurosFlyPlanCube;
  tBarPosition: number;      // 0.0 (PVW) -> 1.0 (PGM)
  tBarVelocity: number;
  tBarTarget: number;
  transitionMode: TBarTransitionMode;
  cauchyPrismIndex: number;
  lastQpskBroadcastFrame: Qpsk132Frame;
  studioGeomSeal: GeomSealReport;
  soaStudioBuffer: SoAHolographicBuffer;
  soaPhysics: PauliSoAPhysicsState;
  lastCommercialConversion: {
    planTitle: string;
    dailyRateP33: string;
    solidityMethod: string;
    abiSelector: string;
    txPayloadHex: string;
    ipfsCidSha256: string;
  } | null;
}

export function createSegurosFlyBroadcastEngine(soaSlots = 64): SegurosFlyBroadcastState {
  const activeChannel = SEGUROSFLY_CHANNEL_TRACKS[0];
  const activePlan = SEGUROSFLY_PLAN_CUBES[1]; // Plan Plus recomendado por defecto
  const soaStudioBuffer = createSoABuffer(soaSlots);
  const soaPhysics = createPauliSoAPhysicsState(soaSlots);

  // Inicializa nube LiDAR del estudio virtual SegurosFly
  const studioPoints = Array.from({ length: soaSlots }, (_, i) => {
    const theta = i * 2.39996323;
    const y = 1 - (i / Math.max(1, soaSlots - 1)) * 2;
    const r = Math.sqrt(Math.max(0, 1 - y * y)) * 1.6;
    return {
      x: Math.cos(theta) * r,
      y: y * 1.2,
      z: Math.sin(theta) * r,
      intensity: 0.85,
    };
  });

  const lidarInit = ingestLidarPointsToCube(activePlan.cube6F, soaStudioBuffer, studioPoints);
  const updatedPlan: SegurosFlyPlanCube = {
    ...activePlan,
    cube6F: lidarInit.cube,
  };

  const studioGeomSeal = evaluateGeomSeal('TORUS_T2', 'PHI_FIBONACCI', 457.84, 2);
  const qpsk = encodeQpsk132Frame([activeChannel.primeIndex, 0, 2, 7], [1920, 1080, 60]);

  return {
    onAir: true,
    frameCount: 0,
    activeChannel,
    activePlan: updatedPlan,
    tBarPosition: 1.0,
    tBarVelocity: 0,
    tBarTarget: 1.0,
    transitionMode: 'MIX',
    cauchyPrismIndex: cauchyRefractiveIndex(546.1), // Línea verde Fraunhofer
    lastQpskBroadcastFrame: qpsk,
    studioGeomSeal,
    soaStudioBuffer,
    soaPhysics,
    lastCommercialConversion: null,
  };
}

/**
 * Avanza 1 fotograma determinista (60 FPS -> dt = 1/60s) del canal SegurosFly TV:
 * integra la transición viscoelástica del T-Bar, la física fluida del estudio y emite QPSK.
 */
export function tickSegurosFlyBroadcastFrame(
  state: SegurosFlyBroadcastState,
  dt = 1 / 60,
): SegurosFlyBroadcastState {
  const nextFrame = state.frameCount + 1;
  const timeSec = nextFrame * dt;

  // 1. Dinámica viscoelástica Kelvin-Voigt para el conmutador T-Bar
  const kv = stepKelvinVoigt(state.tBarPosition, state.tBarVelocity, state.tBarTarget, dt, 24.0, 8.0);
  const shouldRender =
    passesWeberFechnerThreshold(state.tBarPosition, kv.nextStrain, 0.005) || nextFrame % 15 === 0;

  if (shouldRender) {
    stepPauliSoAPhysics(state.soaStudioBuffer, state.soaPhysics, timeSec, dt, {
      curlGain: 0.25,
      nemesisGamma: 0.05,
    });
  }

  const qpsk = encodeQpsk132Frame(
    [state.activeChannel.primeIndex, nextFrame % 33],
    [nextFrame, Math.round(kv.nextStrain * 1000), 60],
  );

  return {
    ...state,
    frameCount: nextFrame,
    tBarPosition: Number(kv.nextStrain.toFixed(4)),
    tBarVelocity: Number(kv.nextVelocity.toFixed(4)),
    lastQpskBroadcastFrame: qpsk,
  };
}

/**
 * Cambia de canal en la parrilla 24/7 (Matriz / Schengen / VIP) iniciando transición T-Bar.
 */
export function switchSegurosFlyChannel(
  state: SegurosFlyBroadcastState,
  channelId: SegurosFlyChannelTrack['channelId'],
  mode: TBarTransitionMode = 'MIX',
): SegurosFlyBroadcastState {
  const found = SEGUROSFLY_CHANNEL_TRACKS.find((c) => c.channelId === channelId) ?? state.activeChannel;
  return {
    ...state,
    activeChannel: found,
    transitionMode: mode,
    tBarPosition: mode === 'CUT' ? 1.0 : 0.0,
    tBarVelocity: 0,
    tBarTarget: 1.0,
  };
}

/**
 * Interacción Raycasting 3D en pantalla en vivo:
 * Al tocar un plan en el estudio virtual, dispara su Smart Contract Solidity y ancla CID IPFS.
 */
export function triggerSegurosFlyPlanRaycast(
  state: SegurosFlyBroadcastState,
  planId: SegurosFlyPlanCube['planId'],
  rayOrigin: [number, number, number] = [0, 0, 3],
): SegurosFlyBroadcastState {
  const plan = SEGUROSFLY_PLAN_CUBES.find((p) => p.planId === planId) ?? state.activePlan;
  const triggeredCube = raycastCubeAndTriggerSolidity(
    plan.cube6F,
    state.soaStudioBuffer,
    rayOrigin,
    [0, 0, -1],
    0.85,
    plan.solidityMethod,
  );

  const updatedPlan: SegurosFlyPlanCube = {
    ...plan,
    cube6F: triggeredCube,
  };

  const sol = triggeredCube.lastSolidityCall;
  return {
    ...state,
    activePlan: updatedPlan,
    lastCommercialConversion: sol
      ? {
          planTitle: plan.title,
          dailyRateP33: `$${formatRationalP33(plan.dailyRateUsdP33)} USD/día`,
          solidityMethod: sol.contractMethod,
          abiSelector: sol.abiSelectorHex,
          txPayloadHex: sol.txPayloadHex,
          ipfsCidSha256: triggeredCube.immutableCidSha256,
        }
      : state.lastCommercialConversion,
  };
}

