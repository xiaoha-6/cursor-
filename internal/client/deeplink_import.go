package client

import (
	"fmt"

	"cursor/internal/deeplink"
	"cursor/internal/logger"
)

func (s *ProxyService) ImportDeeplink(raw string) (UserConfig, deeplink.ImportedEvent, error) {
	event := deeplink.ImportedEvent{}
	if s == nil {
		return UserConfig{}, event, fmt.Errorf("配置服务未初始化")
	}
	payload, err := deeplink.Parse(raw)
	if err != nil {
		return UserConfig{}, event, err
	}

	s.configMu.Lock()
	defer s.configMu.Unlock()

	cfg, err := s.loadUserConfig()
	if err != nil {
		return UserConfig{}, event, fmt.Errorf("读取当前配置失败: %w", err)
	}
	merged, updated, err := deeplink.ApplyImport(cfg, payload)
	if err != nil {
		return UserConfig{}, event, fmt.Errorf("写入导入配置失败: %w", err)
	}
	if err := s.saveUserConfig(merged); err != nil {
		return UserConfig{}, event, fmt.Errorf("保存导入配置失败: %w", err)
	}
	persisted, err := s.loadUserConfig()
	if err != nil {
		return UserConfig{}, event, fmt.Errorf("重新读取导入配置失败: %w", err)
	}
	event = deeplink.ImportedEvent{
		DisplayName: payload.DisplayName,
		Updated:     updated,
	}
	logger.Infof("网页导入模型成功: name=%s updated=%v model=%s", payload.DisplayName, updated, payload.ModelID)
	return persisted, event, nil
}
