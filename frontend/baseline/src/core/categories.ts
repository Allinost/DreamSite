import type { ModuleCategory } from './types';

export const moduleCategoryLabels: Record<ModuleCategory, string> = {
  companion: '陪伴对话',
  content: '内容聚合',
  play: '互动娱乐',
  record: '记录纪念',
  create: '创作工具',
  decor: '装扮氛围',
  social: '社区分享',
  system: '系统能力',
};

export const moduleCategoryOrder: ModuleCategory[] = [
  'companion',
  'content',
  'play',
  'record',
  'create',
  'decor',
  'social',
  'system',
];
