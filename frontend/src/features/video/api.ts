import { publicApi } from "../../shared/api/clients";
import type { VideoJob, VideoStyleCategory } from "../../shared/types/studio";

export interface StartVideoPayload {
  voiceStyle: string;
  topic: string;
  script: string;
  sourceBaseName: string;
  format: "9:16" | "16:9";
  duration: string;
  visualStyle: string;
  theme: string;
  voice: string;
  model: string;
  agent: string;
  projectName: string;
  useWebAuth?: boolean;
  geminiAccountId?: string;
}

export interface SkillVideoStyleItem {
  id: string;
  code: string;
  name: string;
  category: VideoStyleCategory;
  defaultFormat: "9:16" | "16:9";
  defaultDuration: string;
  engine: string;
  summary: string;
  reference?: string;
  source: string;
}

export interface SkillVoiceStyleItem {
  id: string;
  name: string;
  prompt: string;
  appliesTo?: string[];
  source: string;
}

export interface VideoSkillCatalogResponse {
  ok: boolean;
  videoStyles: SkillVideoStyleItem[];
  voiceStyles: SkillVoiceStyleItem[];
  skillFile: string;
  voiceStyleFile: string;
  updatedAt: string;
}

export async function getVideoSkillCatalog(): Promise<VideoSkillCatalogResponse> {
  const res = await publicApi.get<VideoSkillCatalogResponse>("/video/skill-catalog", {
    params: { _t: Date.now() },
  });
  return res.data;
}

export async function startVideoJob(payload: StartVideoPayload): Promise<VideoJob> {
  const res = await publicApi.post<{ ok: boolean; job: VideoJob }>("/video/generate", payload);
  return res.data.job;
}

export async function getVideoJob(id: string): Promise<VideoJob> {
  const res = await publicApi.get<{ ok: boolean; job: VideoJob }>(
    `/video/jobs/${encodeURIComponent(id)}`
  );
  return res.data.job;
}

export async function cancelVideoJob(id: string): Promise<void> {
  await publicApi.post(`/video/jobs/${encodeURIComponent(id)}/cancel`);
}
