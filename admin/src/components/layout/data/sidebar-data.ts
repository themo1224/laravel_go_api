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
      title: 'Callcap',
      items: [
        {
          title: 'Balances',
          url: '/',
          icon: LayoutDashboard,
        },
        {
          title: 'Grants',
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
