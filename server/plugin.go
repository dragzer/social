// Package social contributes the third-party login providers as one
// installable plugin. At install time the administrator selects which of the
// providers to open; only those appear in the catalog, config form and login
// pages. Admin (sys_user) and member providers are separated by UserType so
// enabling this plugin can never leak wechat_mini into the admin login page.
package social

import (
	"dragz-admin/server/internal/plugin"
	"dragz-admin/server/platform/oauth"
)

type Plugin struct{}

func (Plugin) Meta() plugin.Meta {
	return plugin.Meta{
		ID:          "social",
		Name:        "社交登录",
		Version:     "0.1.0",
		Description: "后台管理员与会员端的 OAuth2/OIDC 登录方式（安装时选择开放的厂商）",
		DependsOn:   []string{"system"},
		Order:       100,
		Builtin:     false,
		// The install dialog writes the chosen provider types into this
		// sys_config key; the catalog and all login handlers read it back.
		ProviderSelectionKey: "social.enabledProviders",
		NoUninstall:          true,
	}
}

func (Plugin) Routes() []plugin.Route { return nil }

// AuthProviders lists every provider this plugin owns. The eight admin
// providers and three member providers are distinguished by UserType, which is
// intrinsic to each provider type and enforced by the kernel.
func (Plugin) AuthProviders() []oauth.AuthProviderSpec {
	return []oauth.AuthProviderSpec{
		// Admin surface (sys_user)
		{
			Type: "apple", UserType: oauth.UserTypeAdmin,
			LabelKey: "system.settings.authProvider.typeApple", IconKey: "apple",
			SingleInstance: true, Defaults: mustDefaults("apple"),
		},
		{
			Type: "dingtalk", UserType: oauth.UserTypeAdmin,
			LabelKey: "system.settings.authProvider.typeDingtalk", IconKey: "dingtalk",
			SingleInstance: true, Defaults: mustDefaults("dingtalk"),
		},
		{
			Type: "feishu", UserType: oauth.UserTypeAdmin,
			LabelKey: "system.settings.authProvider.typeFeishu", IconKey: "feishu",
			SingleInstance: true, Defaults: mustDefaults("feishu"),
		},
		{
			Type: "github", UserType: oauth.UserTypeAdmin,
			LabelKey: "system.settings.authProvider.typeGithub", IconKey: "github",
			SingleInstance: true, Defaults: mustDefaults("github"),
		},
		{
			Type: "gitlab", UserType: oauth.UserTypeAdmin,
			LabelKey: "system.settings.authProvider.typeGitlab", IconKey: "gitlab",
			SingleInstance: true, Defaults: mustDefaults("gitlab"),
		},
		{
			Type: "google", UserType: oauth.UserTypeAdmin,
			LabelKey: "system.settings.authProvider.typeGoogle", IconKey: "google",
			SingleInstance: true, Defaults: mustDefaults("google"),
		},
		{
			Type: "wechat", UserType: oauth.UserTypeAdmin,
			LabelKey: "system.settings.authProvider.typeWechat", IconKey: "wechat",
			SingleInstance: true, Defaults: mustDefaults("wechat"),
		},
		{
			Type: "wecom", UserType: oauth.UserTypeAdmin,
			LabelKey: "system.settings.authProvider.typeWecom", IconKey: "wecom",
			SingleInstance: true, Defaults: mustDefaults("wecom"),
			ExtraFields: []string{"agentId"},
		},
		// Member surface
		{
			Type: "wechat_mini", UserType: oauth.UserTypeMember,
			LabelKey: "system.settings.authProvider.typeWechatMini", IconKey: "wechat_mini",
			SingleInstance: true,
		},
		{
			Type: "wechat_mp", UserType: oauth.UserTypeMember,
			LabelKey: "system.settings.authProvider.typeWechatMp", IconKey: "wechat_mp",
			SingleInstance: true,
		},
		{
			Type: "douyin", UserType: oauth.UserTypeMember,
			LabelKey: "system.settings.authProvider.typeDouyin", IconKey: "douyin",
			SingleInstance: true,
		},
	}
}

func mustDefaults(providerType string) oauth.Endpoints {
	defaults, _ := oauth.DefaultEndpointsFor(providerType)
	return defaults
}
