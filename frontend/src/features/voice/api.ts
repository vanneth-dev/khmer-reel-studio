import { publicApi } from "../../shared/api/clients";
import { env } from "../../shared/config/env";
import type { AudioFileItem } from "../../shared/types/studio";

export interface VoiceCatalogItem {
  id: string;
  name: string;
  nameKm: string;
  gender: "male" | "female";
  languageTag: string;
  accentTag: string;
  vibeEn: string;
  vibeKm: string;
  engine: "gemini" | "edge" | "desktop";
  usageLabelEn: string;
  usageLabelKm: string;
  khmerScore: number;
  recommendedModel: string;
  previewTextKm: string;
  previewCached?: boolean;
  badgeColor: string;
  isDefault?: boolean;
}

export interface TonePresetItem {
  id: string;
  labelEn: string;
  labelKm: string;
  vibeEn: string;
  vibeKm: string;
  prompt: string;
  defaultSpeed: number;
}

export interface DialogueTurn {
  speaker: string;
  voice: string;
  style?: string;
  text: string;
}

export interface ExampleScriptItem {
  id: string;
  labelEn: string;
  labelKm: string;
  mode: "single" | "dialogue";
  toneId: string;
  text?: string;
  turns?: DialogueTurn[];
}

export interface VoiceSidecarCue {
  index: number;
  startSec: number;
  endSec: number;
  speaker?: string;
  voice?: string;
  text: string;
}

export interface VoiceSidecarJSON {
  baseName: string;
  mode: "single" | "dialogue" | string;
  voice: string;
  model: string;
  speed: number;
  durationSec: number;
  script: string;
  turns?: DialogueTurn[];
  cues: VoiceSidecarCue[];
  createdAt: string;
}

export interface VoiceCatalogResponse {
  ok: boolean;
  defaultModel: string;
  defaultVoice: string;
  defaultSpeed: number;
  voices: VoiceCatalogItem[];
  tonePresets: TonePresetItem[];
  exampleScripts: ExampleScriptItem[];
}

export interface VoiceCloneRefItem {
  name: string;
  label: string;
  sizeBytes: number;
  durationSec: number;
}

export interface VoiceCloneStatus {
  ok: boolean;
  installed: boolean;
  pythonPath?: string;
  seedVcDir?: string;
  refsDir: string;
  references: VoiceCloneRefItem[];
  installHint: string;
}

export interface GenerateVoicePayload {
  filename: string;
  model: string;
  voice: string;
  style: string;
  text: string;
  speed: number;
  enableSfx: boolean;
  sfxLevel: string;
  apiKey?: string;
  voiceCloneRef?: string;
  voiceCloneSteps?: number;
}

export interface GenerateDialoguePayload {
  filename: string;
  model: string;
  style: string;
  speed: number;
  pauseMs: number;
  enableSfx: boolean;
  sfxLevel: string;
  apiKey?: string;
  turns: DialogueTurn[];
}

export interface GenerateVoiceResult {
  ok: boolean;
  baseName: string;
  mp3File: string;
  wavFile: string;
  srtFile?: string;
  vttFile?: string;
  txtFile?: string;
  jsonFile?: string;
  cueCount?: number;
  cues?: VoiceSidecarCue[];
  durationSec: number;
  modelUsed: string;
  voice: string;
}

export async function getVoiceCatalog(): Promise<VoiceCatalogResponse> {
  const res = await publicApi.get<VoiceCatalogResponse>("/tts/catalog");
  return res.data;
}

export async function getVoiceCloneStatus(): Promise<VoiceCloneStatus> {
  const res = await publicApi.get<VoiceCloneStatus>("/tts/voice-clone/status");
  return res.data;
}

export async function uploadVoiceCloneRef(
  file: File,
  name?: string,
): Promise<{ ok: boolean; uploaded: string; status: VoiceCloneStatus }> {
  const form = new FormData();
  form.append("file", file);
  if (name?.trim()) form.append("name", name.trim());
  const res = await publicApi.post<{ ok: boolean; uploaded: string; status: VoiceCloneStatus }>(
    "/tts/voice-clone/upload",
    form,
    { headers: { "Content-Type": "multipart/form-data" }, timeout: 60000 },
  );
  return res.data;
}

export async function seedGoogleVoiceRef(
  voice: "Charon" | "Kore" = "Charon",
): Promise<{ ok: boolean; uploaded: string; status: VoiceCloneStatus }> {
  const res = await publicApi.post<{ ok: boolean; uploaded: string; status: VoiceCloneStatus }>(
    "/tts/voice-clone/seed-google-ref",
    { voice },
    { timeout: 120000 },
  );
  return res.data;
}

export async function deleteVoiceCloneRef(name: string): Promise<VoiceCloneStatus> {
  const res = await publicApi.delete<VoiceCloneStatus>(
    `/tts/voice-clone/ref/${encodeURIComponent(name)}`,
  );
  return res.data;
}

export function voicePreviewUrl(
  voiceId: string,
  refreshOrOpts?: boolean | { refresh?: boolean; style?: string },
): string {
  const params = new URLSearchParams();
  if (typeof refreshOrOpts === "boolean") {
    if (refreshOrOpts) params.set("refresh", "1");
  } else if (refreshOrOpts) {
    if (refreshOrOpts.refresh) params.set("refresh", "1");
    if (refreshOrOpts.style?.trim()) params.set("style", refreshOrOpts.style.trim());
  }
  const qs = params.toString();
  return `${env.apiBaseUrl}/tts/preview/${encodeURIComponent(voiceId)}${qs ? `?${qs}` : ""}`;
}

export function audioAssetUrl(filename: string, download = false): string {
  const base = `${env.apiBaseUrl}/audio/${encodeURIComponent(filename)}`;
  return download ? `${base}?download=1` : base;
}

export async function listAudioFiles(): Promise<AudioFileItem[]> {
  const res = await publicApi.get<{ files: AudioFileItem[] }>("/files");
  return res.data.files ?? [];
}

export async function generateVoice(
  payload: GenerateVoicePayload
): Promise<GenerateVoiceResult> {
  const res = await publicApi.post<GenerateVoiceResult>("/generate", payload, {
    timeout: 600000,
  });
  return res.data;
}

export async function generateDialogue(
  payload: GenerateDialoguePayload
): Promise<GenerateVoiceResult> {
  const res = await publicApi.post<GenerateVoiceResult>("/tts/dialogue", payload, {
    timeout: 300000,
  });
  return res.data;
}

export async function fetchVoiceSidecar(
  baseName: string
): Promise<VoiceSidecarJSON | null> {
  try {
    const res = await publicApi.get<VoiceSidecarJSON>(
      `/audio/${encodeURIComponent(`${baseName}.json`)}`
    );
    return res.data;
  } catch {
    return null;
  }
}

export async function renameAudioFile(
  baseName: string,
  newName: string
): Promise<{ ok: boolean; baseName: string }> {
  const res = await publicApi.patch<{ ok: boolean; baseName: string }>(
    `/files/${encodeURIComponent(baseName)}`,
    { newName }
  );
  return res.data;
}

export async function deleteAudioFile(baseName: string): Promise<void> {
  await publicApi.delete(`/files/${encodeURIComponent(baseName)}`);
}
