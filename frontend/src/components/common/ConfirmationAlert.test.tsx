import { describe, it, expect, vi } from 'vitest'
import { render, screen, fireEvent } from '@/test/utils'
import ConfirmationAlert from './ConfirmationAlert'

describe('ConfirmationAlert', () => {
  const defaultProps = {
    isOpen: true,
    title: 'Test Title',
    message: 'Test message content',
    onConfirm: vi.fn(),
    onCancel: vi.fn(),
  }

  it('renders nothing when isOpen is false', () => {
    render(<ConfirmationAlert {...defaultProps} isOpen={false} />)

    expect(screen.queryByText('Test Title')).not.toBeInTheDocument()
  })

  it('renders title and message when isOpen is true', () => {
    render(<ConfirmationAlert {...defaultProps} />)

    expect(screen.getByText('Test Title')).toBeInTheDocument()
    expect(screen.getByText('Test message content')).toBeInTheDocument()
  })

  it('renders default button text', () => {
    render(<ConfirmationAlert {...defaultProps} />)

    expect(screen.getByText('확인')).toBeInTheDocument()
    expect(screen.getByText('취소')).toBeInTheDocument()
  })

  it('renders custom button text', () => {
    render(
      <ConfirmationAlert
        {...defaultProps}
        confirmText="삭제"
        cancelText="돌아가기"
      />
    )

    expect(screen.getByText('삭제')).toBeInTheDocument()
    expect(screen.getByText('돌아가기')).toBeInTheDocument()
  })

  it('calls onConfirm when confirm button is clicked', () => {
    const onConfirm = vi.fn()
    render(<ConfirmationAlert {...defaultProps} onConfirm={onConfirm} />)

    fireEvent.click(screen.getByText('확인'))

    expect(onConfirm).toHaveBeenCalledTimes(1)
  })

  it('calls onCancel when cancel button is clicked', () => {
    const onCancel = vi.fn()
    render(<ConfirmationAlert {...defaultProps} onCancel={onCancel} />)

    fireEvent.click(screen.getByText('취소'))

    expect(onCancel).toHaveBeenCalledTimes(1)
  })

  it('calls onCancel when overlay is clicked', () => {
    const onCancel = vi.fn()
    const { container } = render(<ConfirmationAlert {...defaultProps} onCancel={onCancel} />)

    // Click the overlay (first div)
    const overlay = container.firstChild as HTMLElement
    fireEvent.click(overlay)

    expect(onCancel).toHaveBeenCalledTimes(1)
  })

  it('does not call onCancel when dialog content is clicked', () => {
    const onCancel = vi.fn()
    render(<ConfirmationAlert {...defaultProps} onCancel={onCancel} />)

    // Click on the title (inside the dialog)
    fireEvent.click(screen.getByText('Test Title'))

    expect(onCancel).not.toHaveBeenCalled()
  })

  it('preserves whitespace in message', () => {
    const messageWithNewlines = 'Line 1\nLine 2\nLine 3'
    render(<ConfirmationAlert {...defaultProps} message={messageWithNewlines} />)

    const message = screen.getByText(/Line 1/)
    expect(message).toHaveStyle({ whiteSpace: 'pre-wrap' })
  })
})
