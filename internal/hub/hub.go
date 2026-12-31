package hub

import (
	"net/http"
	"sync"

	"khmer-reel-studio/go/internal/config"
	"khmer-reel-studio/go/internal/crypto"
	"khmer-reel-studio/go/internal/db"
	"khmer-reel-studio/go/internal/facebook"
	"khmer-reel-studio/go/internal/geminiauth"
	"khmer-reel-studio/go/internal/projects"
	"khmer-reel-studio/go/internal/tts"
	"khmer-reel-studio/go/internal/video"
	"khmer-reel-studio/go/internal/youtube"
)

type Handler struct {
	cfg        config.AppConfig
	socialDB   *db.SocialDB
	cipher     *crypto.TokenCipher
	projects   *projects.Handler
	video      *video.Handler
	facebook   *facebook.Handler
	youtube    *youtube.Handler
	geminiAuth *geminiauth.Manager
	tts        *tts.Handler
	httpClient *http.Client

	autoGenMu   sync.Mutex
	autoGenLive AutoGenLiveState

	newsAutoMu      sync.Mutex
	newsAutoRunning bool

	channelAuthMu   sync.Mutex
	channelSessions map[string]*ChannelConnectSession
}

func NewHandler(
	cfg config.AppConfig,
	socialDB *db.SocialDB,
	cipher *crypto.TokenCipher,
	proj *projects.Handler,
	vid *video.Handler,
	fb *facebook.Handler,
	yt *youtube.Handler,
	geminiAuth *geminiauth.Manager,
	httpClient *http.Client,
) *Handler {
	return &Handler{
		cfg:             cfg,
		socialDB:        socialDB,
		cipher:          cipher,
		projects:        proj,
		video:           vid,
		facebook:        fb,
		youtube:         yt,
		geminiAuth:      geminiAuth,
		httpClient:      httpClient,
		channelSessions: make(map[string]*ChannelConnectSession),
	}
}

func (h *Handler) SetTTS(t *tts.Handler) {
	h.tts = t
}

func (h *Handler) StartWorker() {
	h.startCampaignWorker()
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("PUT /api/facebook/posts/{postId}", h.handleFacebookEditPost)
	mux.HandleFunc("PUT /api/youtube/videos/{videoId}", h.handleYouTubeEditVideo)

	mux.HandleFunc("GET /api/destinations", h.handleListDestinations)
	mux.HandleFunc("GET /api/destinations/{id}/credentials", h.handleGetDestinationCredentials)
	mux.HandleFunc("POST /api/destinations", h.handleCreateDestination)
	mux.HandleFunc("PUT /api/destinations/{id}", h.handleUpdateDestination)
	mux.HandleFunc("DELETE /api/destinations/{id}", h.handleDeleteDestination)
	mux.HandleFunc("POST /api/destinations/{id}/check", h.handleCheckDestination)

	// Unified 1-click multi-platform channel connect & discovery
	mux.HandleFunc("GET /api/channels/overview", h.handleChannelsOverview)
	mux.HandleFunc("POST /api/channels/refresh-all", h.handleChannelsRefreshAll)
	mux.HandleFunc("GET /api/channels/connect/{sessionId}/status", h.handleChannelConnectStatus)
	mux.HandleFunc("POST /api/channels/connect/{sessionId}/cancel", h.handleChannelConnectCancel)
	mux.HandleFunc("POST /api/channels/connect/youtube/start", h.handleStartYouTubeConnect)
	mux.HandleFunc("GET /api/channels/connect/youtube/callback", h.handleYouTubeOAuthCallback)
	mux.HandleFunc("POST /api/channels/connect/youtube/save", h.handleSaveDiscoveredChannels)
	mux.HandleFunc("POST /api/channels/connect/meta/start", h.handleStartMetaConnect)
	mux.HandleFunc("GET /api/channels/connect/meta/callback", h.handleMetaOAuthCallback)
	mux.HandleFunc("POST /api/channels/connect/meta/save", h.handleSaveDiscoveredChannels)
	mux.HandleFunc("POST /api/channels/connect/tiktok/start", h.handleStartTikTokConnect)
	mux.HandleFunc("GET /api/channels/connect/tiktok/callback", h.handleTikTokOAuthCallback)
	mux.HandleFunc("POST /api/channels/connect/tiktok/save", h.handleSaveDiscoveredChannels)
	mux.HandleFunc("POST /api/channels/connect/telegram/verify-save", h.handleTelegramVerifyAndSave)

	mux.HandleFunc("GET /api/destination-groups", h.handleListDestinationGroups)
	mux.HandleFunc("POST /api/destination-groups", h.handleSaveDestinationGroup)
	mux.HandleFunc("PUT /api/destination-groups/{id}", h.handleSaveDestinationGroup)
	mux.HandleFunc("DELETE /api/destination-groups/{id}", h.handleDeleteDestinationGroup)

	mux.HandleFunc("GET /api/campaigns", h.handleListCampaigns)
	mux.HandleFunc("POST /api/campaigns", h.handleCreateCampaign)
	mux.HandleFunc("PUT /api/campaigns/{id}", h.handleEditCampaign)
	mux.HandleFunc("DELETE /api/campaigns/{id}", h.handleDeleteCampaign)
	mux.HandleFunc("POST /api/campaigns/{id}/approve", h.handleApproveCampaign)
	mux.HandleFunc("POST /api/campaigns/{id}/cancel", h.handleCancelCampaign)
	mux.HandleFunc("POST /api/campaigns/{id}/retry-failed", h.handleRetryCampaignFailed)
	mux.HandleFunc("POST /api/campaigns/{id}/jobs/{jobId}/retry", h.handleRetryCampaignFailed)
	mux.HandleFunc("PUT /api/campaigns/{id}/jobs/{jobId}", h.handleEditCampaignJob)
	mux.HandleFunc("DELETE /api/campaigns/{id}/jobs/{jobId}", h.handleDeleteCampaignJob)
	mux.HandleFunc("POST /api/campaigns/{id}/jobs/{jobId}/refresh", h.handleRefreshCampaignJobStatus)
	mux.HandleFunc("GET /api/published-videos", h.handleListPublishedVideos)
	mux.HandleFunc("PUT /api/destinations/{destId}/posts/{remoteId}", h.handleEditDestinationRemotePost)
	mux.HandleFunc("DELETE /api/destinations/{destId}/posts/{remoteId}", h.handleDeleteDestinationRemotePost)
	mux.HandleFunc("POST /api/destinations/{destId}/posts/{remoteId}/refresh", h.handleRefreshDestinationRemotePost)

	mux.HandleFunc("GET /api/automation/config", h.handleGetAutomationConfig)
	mux.HandleFunc("PUT /api/automation/config", h.handleSaveAutomationConfig)
	mux.HandleFunc("POST /api/automation/pause", h.handleToggleAutomation(false))
	mux.HandleFunc("POST /api/automation/resume", h.handleToggleAutomation(true))
	mux.HandleFunc("POST /api/automation/emergency-stop", h.handleEmergencyStopAutomation)
	mux.HandleFunc("POST /api/automation/auto-gen/run", h.handleRunAutoGenNow)
	mux.HandleFunc("GET /api/automation/auto-gen/status", h.handleAutoGenStatus)
	mux.HandleFunc("POST /api/research/cambodia-topics", h.handleCambodiaTopicResearch)
	mux.HandleFunc("POST /api/news/generate-post", h.handleGenerateDevNewsPost)
	mux.HandleFunc("POST /api/news/generate-voice", h.handleGenerateNewsVoice)
	mux.HandleFunc("POST /api/news/generate-video", h.handleGenerateNewsVideo)
	mux.HandleFunc("POST /api/news/publish-post", h.handlePublishDevNewsTextPost)
	mux.HandleFunc("POST /api/news/preview-url", h.handlePreviewNewsURL)
	mux.HandleFunc("GET /api/news/logs", h.handleListNewsPostLogs)
	mux.HandleFunc("DELETE /api/news/logs/{id}", h.handleDeleteNewsPostLog)
	mux.HandleFunc("GET /api/research/topics", h.handleListResearchTopics)
	mux.HandleFunc("PATCH /api/research/topics/{id}", h.handleUpdateResearchTopicStatus)
	mux.HandleFunc("GET /api/research/chat-history", h.handleListAIChatHistory)
	mux.HandleFunc("DELETE /api/research/chat-history/{id}", h.handleDeleteAIChatHistory)

	mux.HandleFunc("GET /api/dashboard/summary", h.handleDashboardSummary)
	mux.HandleFunc("GET /api/analytics", h.handleGetAnalytics)
	mux.HandleFunc("POST /api/analytics/sync", h.handleSyncAnalytics)
	mux.HandleFunc("GET /api/analytics/intelligence", h.handleGetSystemIntelligence)
	mux.HandleFunc("GET /api/analytics/report", h.handleGetAnalyticsReport)
	mux.HandleFunc("POST /api/analytics/report/save", h.handleSaveAnalyticsReport)
	mux.HandleFunc("GET /api/analytics/hook-audit", h.handleGetHookAudit)
	mux.HandleFunc("POST /api/analytics/hook-audit/sync-csv", h.handleSyncHookAuditCSV)
	mux.HandleFunc("PUT /api/analytics/hook-audit/rules", h.handleSaveHookRules)

	mux.HandleFunc("GET /api/mmo/unscheduled", h.handleMMOUnscheduled)
	mux.HandleFunc("POST /api/mmo/bulk-schedule", h.handleMMOBulkSchedule)
}
