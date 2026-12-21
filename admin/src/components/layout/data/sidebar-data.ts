import {
  KeyRound,
  LayoutDashboard,
  Monitor,
  Palette,
  Receipt,
  Settings,
} from 'lucide-react'
import { type SidebarData } from '../types'

export const sidebarData: SidebarData = {
  navGroups: [
    {
      title: 'WORKSPACE',
      items: [
        {
          title: 'Spend overview',
          url: '/',
          icon: LayoutDashboard,
        },
        {
          title: 'Agent access',
          url: '/grants',
          icon: KeyRound,
        },
        {
          title: 'Executions',
          url: '/executions',
          icon: Receipt,
        },
      ],
    },
    {
      title: 'Other',
      items: [
        {
          title: 'Settings',
          icon: Settings,
          items: [
            {
              title: 'Appearance',
              url: '/settings/appearance',
              icon: Palette,
            },
            {
              title: 'Display',
              url: '/settings/display',
              icon: Monitor,
            },
          ],
        },
      ],
    },
  ],
}
