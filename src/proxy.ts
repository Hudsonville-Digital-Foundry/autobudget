import { NextRequest, NextResponse } from 'next/server'
import { getSessionCookie } from 'better-auth/cookies'

export async function proxy(request: NextRequest) {
  const sessionCookie = getSessionCookie(request)
  const { pathname } = request.nextUrl

  const isAppRoute = pathname.startsWith('/app')
  const isAuthRoute = pathname.startsWith('/sign-in') || pathname.startsWith('/sign-up')

  // THIS IS NOT SECURE!
  // This is the recommended approach to optimistically redirect users.
  // We recommend handling auth checks in each page/route.
  if (isAppRoute && !sessionCookie) {
    return NextResponse.redirect(new URL('/sign-in', request.url))
  }

  if (isAuthRoute && sessionCookie) {
    return NextResponse.redirect(new URL('/app', request.url))
  }

  return NextResponse.next()
}

export const config = {
  matcher: ['/app/:path*', '/sign-in', '/sign-up'],
}
