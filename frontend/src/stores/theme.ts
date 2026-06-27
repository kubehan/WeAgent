import { defineStore } from 'pinia'
import { ref, watch } from 'vue'
import type { ThemeConfig } from '@/types'

const themes: ThemeConfig[] = [
  {
    name: 'neon',
    label: '霓虹未来',
    primary: '#00f5ff',
    background: '#0a0a1a',
    surface: '#141428',
    text: '#e0e0ff',
    accent: '#ff00ff',
  },
  {
    name: 'matrix',
    label: '黑客帝国',
    primary: '#00ff41',
    background: '#000000',
    surface: '#0a1a0a',
    text: '#00cc33',
    accent: '#0088ff',
  },
  {
    name: 'deepblue',
    label: '深海蓝',
    primary: '#4fc3f7',
    background: '#0d1520',
    surface: '#1a2332',
    text: '#b0c4de',
    accent: '#7c4dff',
  },
  {
    name: 'aurora',
    label: '极光',
    primary: '#00ff87',
    background: '#0f0c29',
    surface: '#1a1a3e',
    text: '#e0e0ff',
    accent: '#60efff',
  },
  {
    name: 'cyber',
    label: '赛博朋克',
    primary: '#f0e68c',
    background: '#1a0a2e',
    surface: '#2d1b4e',
    text: '#e0c0ff',
    accent: '#ff6b35',
  },
]

export const useThemeStore = defineStore('theme', () => {
  const currentTheme = ref<ThemeConfig>(themes[0])
  const themeName = ref(localStorage.getItem('weagent-theme') || 'neon')

  function applyTheme(theme: ThemeConfig) {
    const root = document.documentElement
    root.style.setProperty('--color-primary', theme.primary)
    root.style.setProperty('--color-background', theme.background)
    root.style.setProperty('--color-surface', theme.surface)
    root.style.setProperty('--color-text', theme.text)
    root.style.setProperty('--color-accent', theme.accent)
    currentTheme.value = theme
  }

  function setTheme(name: string) {
    const theme = themes.find(t => t.name === name)
    if (theme) {
      themeName.value = name
      applyTheme(theme)
      localStorage.setItem('weagent-theme', name)
    }
  }

  const availableThemes = themes

  setTheme(themeName.value)

  return {
    currentTheme,
    themeName,
    availableThemes,
    setTheme,
  }
})
