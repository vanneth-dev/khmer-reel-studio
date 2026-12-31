import React, { useCallback, useEffect, useState } from "react";
import { Navigate, Route, Routes } from "react-router-dom";
import { publicApi } from "./shared/api/clients";
import { DashboardShell } from "./shared/components/DashboardShell";
import { SetupWizardModal } from "./shared/components/SetupWizardModal";
import { getAppSettings } from "./features/settings/api";
import type {
  AudioFileItem,
  StudioConfig,
  StudioMemory,
  StudioProject,
} from "./shared/types/studio";
import { OverviewPage } from "./features/overview";
import { VoiceStudioPage, listAudioFiles } from "./features/voice";
import { VideoStudioPage } from "./features/video";
import { ProjectsPage, listStudioProjects } from "./features/projects";
import { PublishPage } from "./features/publish";
import { MemoryPage, getStudioMemory } from "./features/memory";
import { GeminiAuthPage } from "./features/gemini-auth";
import { SettingsPage } from "./features/settings";
import { AccountsPage } from "./features/accounts";
import { AIResearchPage } from "./features/research";
import { AnalyticsPage } from "./features/analytics";
import { AuditLogsPage } from "./features/logs";
import { AutomationPage } from "./features/automation";
import { CalendarPage } from "./features/calendar";

export const App: React.FC = () => {
  const [config, setConfig] = useState<StudioConfig | null>(null);
  const [files, setFiles] = useState<AudioFileItem[]>([]);
  const [projects, setProjects] = useState<StudioProject[]>([]);
  const [memory, setMemory] = useState<StudioMemory | null>(null);
  const [healthy, setHealthy] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const [wizardOpen, setWizardOpen] = useState(false);
  const [wizardChecked, setWizardChecked] = useState(false);
  const [needsSetup, setNeedsSetup] = useState(false);

  const loadAll = useCallback(async () => {
    setRefreshing(true);
    try {
      const [cfgRes, fileList, projectList, memData, settingsData] = await Promise.all([
        publicApi.get<StudioConfig>("/config"),
        listAudioFiles(),
        listStudioProjects().catch(() => [] as StudioProject[]),
        getStudioMemory().catch(() => null),
        getAppSettings().catch(() => null),
      ]);
      setConfig(cfgRes.data);
      setFiles(Array.isArray(fileList) ? fileList : []);
      setProjects(Array.isArray(projectList) ? projectList : []);
      setMemory(memData);
      setHealthy(true);
      if (settingsData) {
        const dismissed = settingsData.values?.setup_dismissed === "true";
        const geminiReady = Boolean(settingsData.readiness?.geminiReady);
        const setupIncomplete = !dismissed && !geminiReady;
        setNeedsSetup(setupIncomplete);
        if (!wizardChecked) {
          setWizardChecked(true);
          if (setupIncomplete) {
            setWizardOpen(true);
          }
        }
      }
    } catch {
      setHealthy(false);
    } finally {
      setRefreshing(false);
    }
  }, [wizardChecked]);

  useEffect(() => {
    void loadAll();
  }, [loadAll]);

  const refreshFiles = useCallback(async () => {
    const next = await listAudioFiles();
    setFiles(Array.isArray(next) ? next : []);
  }, []);

  const refreshProjects = useCallback(async () => {
    const next = await listStudioProjects();
    setProjects(Array.isArray(next) ? next : []);
  }, []);

  const refreshMemory = useCallback(async () => {
    const next = await getStudioMemory();
    setMemory(next);
  }, []);

  return (
    <DashboardShell
      onRefresh={() => void loadAll()}
      refreshing={refreshing}
      serverHealthy={healthy}
      projectCount={Array.isArray(projects) ? projects.length : 0}
      audioCount={Array.isArray(files) ? files.length : 0}
      ruleCount={Array.isArray(memory?.learnedRules) ? memory.learnedRules.length : 0}
    >
      <SetupWizardModal
        open={wizardOpen}
        onClose={() => setWizardOpen(false)}
        onCompleted={() => void loadAll()}
      />
      <Routes>
        <Route
          path="/"
          element={
            <OverviewPage
              config={config}
              projects={projects}
              files={files}
              memory={memory}
              needsSetup={needsSetup}
              onOpenWizard={() => setWizardOpen(true)}
            />
          }
        />
        <Route
          path="/voice"
          element={
            <VoiceStudioPage
              config={config}
              files={files}
              onFilesChanged={refreshFiles}
            />
          }
        />
        <Route
          path="/video"
          element={
            <VideoStudioPage
              config={config}
              projects={projects}
              onJobDone={refreshProjects}
            />
          }
        />
        <Route path="/gemini-auth" element={<GeminiAuthPage />} />
        <Route
          path="/settings"
          element={
            <SettingsPage
              onOpenWizard={() => setWizardOpen(true)}
              onSettingsSaved={() => void loadAll()}
            />
          }
        />
        <Route path="/accounts" element={<AccountsPage />} />
        <Route path="/calendar" element={<CalendarPage projects={projects} />} />
        <Route path="/automation" element={<AutomationPage />} />
        <Route path="/research" element={<AIResearchPage />} />
        <Route path="/analytics" element={<AnalyticsPage />} />
        <Route path="/logs" element={<AuditLogsPage />} />
        <Route path="/projects" element={<ProjectsPage projects={projects} />} />
        <Route path="/projects/*" element={<ProjectsPage projects={projects} />} />
        <Route path="/publish" element={<PublishPage projects={projects} />} />
        <Route path="/facebook" element={<Navigate to="/publish?platform=facebook" replace />} />
        <Route path="/youtube" element={<Navigate to="/publish?platform=youtube" replace />} />
        <Route
          path="/memory"
          element={<MemoryPage memory={memory} onMemoryChanged={refreshMemory} />}
        />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </DashboardShell>
  );
};
