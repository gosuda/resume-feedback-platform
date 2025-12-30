import { describe, it, expect, vi } from 'vitest'
import { render, screen, fireEvent } from '@/test/utils'
import OAuthButtons from './OAuthButtons'

describe('OAuthButtons', () => {
  it('renders all three OAuth provider buttons', () => {
    render(<OAuthButtons />)

    expect(screen.getByText('Google로 로그인')).toBeInTheDocument()
    expect(screen.getByText('카카오로 로그인')).toBeInTheDocument()
    expect(screen.getByText('네이버로 로그인')).toBeInTheDocument()
  })

  it('Google button has correct styling', () => {
    render(<OAuthButtons />)

    const googleButton = screen.getByText('Google로 로그인')
    expect(googleButton).toHaveStyle({ backgroundColor: '#4285F4' })
    expect(googleButton).toHaveStyle({ color: '#FFFFFF' })
  })

  it('Kakao button has correct styling', () => {
    render(<OAuthButtons />)

    const kakaoButton = screen.getByText('카카오로 로그인')
    expect(kakaoButton).toHaveStyle({ backgroundColor: '#FEE500' })
    expect(kakaoButton).toHaveStyle({ color: '#000000' })
  })

  it('Naver button has correct styling', () => {
    render(<OAuthButtons />)

    const naverButton = screen.getByText('네이버로 로그인')
    expect(naverButton).toHaveStyle({ backgroundColor: '#03C75A' })
    expect(naverButton).toHaveStyle({ color: '#FFFFFF' })
  })

  it('clicking Google button redirects to OAuth endpoint', () => {
    // Mock window.location
    const originalLocation = window.location
    const mockLocation = { href: '' }
    Object.defineProperty(window, 'location', {
      value: mockLocation,
      writable: true,
    })

    render(<OAuthButtons />)

    const googleButton = screen.getByText('Google로 로그인')
    fireEvent.click(googleButton)

    expect(mockLocation.href).toContain('/auth/google')

    // Restore
    Object.defineProperty(window, 'location', {
      value: originalLocation,
      writable: true,
    })
  })

  it('clicking Kakao button redirects to OAuth endpoint', () => {
    const originalLocation = window.location
    const mockLocation = { href: '' }
    Object.defineProperty(window, 'location', {
      value: mockLocation,
      writable: true,
    })

    render(<OAuthButtons />)

    const kakaoButton = screen.getByText('카카오로 로그인')
    fireEvent.click(kakaoButton)

    expect(mockLocation.href).toContain('/auth/kakao')

    Object.defineProperty(window, 'location', {
      value: originalLocation,
      writable: true,
    })
  })

  it('clicking Naver button redirects to OAuth endpoint', () => {
    const originalLocation = window.location
    const mockLocation = { href: '' }
    Object.defineProperty(window, 'location', {
      value: mockLocation,
      writable: true,
    })

    render(<OAuthButtons />)

    const naverButton = screen.getByText('네이버로 로그인')
    fireEvent.click(naverButton)

    expect(mockLocation.href).toContain('/auth/naver')

    Object.defineProperty(window, 'location', {
      value: originalLocation,
      writable: true,
    })
  })
})
