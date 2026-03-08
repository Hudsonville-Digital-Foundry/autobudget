'use client'

import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import { Info } from 'lucide-react'

export function TooltipHint({ children }: { children: React.ReactNode }) {
  return (
    <TooltipProvider>
      <Tooltip>
        <TooltipTrigger asChild>
          <Info className="inline size-3.5 ml-1 text-muted-foreground cursor-help shrink-0 hover:text-foreground transition-colors" />
        </TooltipTrigger>
        <TooltipContent className="max-w-xs text-sm leading-snug">
          {children}
        </TooltipContent>
      </Tooltip>
    </TooltipProvider>
  )
}
