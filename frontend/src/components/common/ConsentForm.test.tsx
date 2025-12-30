import { describe, it, expect, vi } from 'vitest'
import { render, screen, fireEvent } from '@/test/utils'
import ConsentForm from './ConsentForm'

describe('ConsentForm', () => {
  const defaultConsents = {
    termsOfService: false,
    privacyPolicy: false,
    thirdPartyDisclosure: false,
  }

  it('renders all consent checkboxes', () => {
    const onChange = vi.fn()
    render(<ConsentForm consents={defaultConsents} onChange={onChange} />)

    expect(screen.getByText('동의 사항')).toBeInTheDocument()
    expect(screen.getByText('전체 동의')).toBeInTheDocument()
    expect(screen.getByText(/서비스 이용약관/)).toBeInTheDocument()
    expect(screen.getByText(/개인정보 처리방침/)).toBeInTheDocument()
    expect(screen.getByText(/제3자 정보 제공/)).toBeInTheDocument()
  })

  it('shows all checkboxes as unchecked when consents are false', () => {
    const onChange = vi.fn()
    render(<ConsentForm consents={defaultConsents} onChange={onChange} />)

    const checkboxes = screen.getAllByRole('checkbox')
    checkboxes.forEach((checkbox) => {
      expect(checkbox).not.toBeChecked()
    })
  })

  it('shows checkboxes as checked when consents are true', () => {
    const onChange = vi.fn()
    const allConsented = {
      termsOfService: true,
      privacyPolicy: true,
      thirdPartyDisclosure: true,
    }
    render(<ConsentForm consents={allConsented} onChange={onChange} />)

    const checkboxes = screen.getAllByRole('checkbox')
    checkboxes.forEach((checkbox) => {
      expect(checkbox).toBeChecked()
    })
  })

  it('calls onChange when termsOfService checkbox is clicked', () => {
    const onChange = vi.fn()
    render(<ConsentForm consents={defaultConsents} onChange={onChange} />)

    const termsCheckbox = screen.getAllByRole('checkbox')[1] // First is "all", second is termsOfService
    fireEvent.click(termsCheckbox)

    expect(onChange).toHaveBeenCalledWith({
      termsOfService: true,
      privacyPolicy: false,
      thirdPartyDisclosure: false,
    })
  })

  it('calls onChange when privacyPolicy checkbox is clicked', () => {
    const onChange = vi.fn()
    render(<ConsentForm consents={defaultConsents} onChange={onChange} />)

    const privacyCheckbox = screen.getAllByRole('checkbox')[2]
    fireEvent.click(privacyCheckbox)

    expect(onChange).toHaveBeenCalledWith({
      termsOfService: false,
      privacyPolicy: true,
      thirdPartyDisclosure: false,
    })
  })

  it('calls onChange when thirdPartyDisclosure checkbox is clicked', () => {
    const onChange = vi.fn()
    render(<ConsentForm consents={defaultConsents} onChange={onChange} />)

    const thirdPartyCheckbox = screen.getAllByRole('checkbox')[3]
    fireEvent.click(thirdPartyCheckbox)

    expect(onChange).toHaveBeenCalledWith({
      termsOfService: false,
      privacyPolicy: false,
      thirdPartyDisclosure: true,
    })
  })

  it('check all sets all consents to true', () => {
    const onChange = vi.fn()
    render(<ConsentForm consents={defaultConsents} onChange={onChange} />)

    const allCheckbox = screen.getAllByRole('checkbox')[0]
    fireEvent.click(allCheckbox)

    expect(onChange).toHaveBeenCalledWith({
      termsOfService: true,
      privacyPolicy: true,
      thirdPartyDisclosure: true,
    })
  })

  it('uncheck all sets all consents to false when all are checked', () => {
    const onChange = vi.fn()
    const allConsented = {
      termsOfService: true,
      privacyPolicy: true,
      thirdPartyDisclosure: true,
    }
    render(<ConsentForm consents={allConsented} onChange={onChange} />)

    const allCheckbox = screen.getAllByRole('checkbox')[0]
    fireEvent.click(allCheckbox)

    expect(onChange).toHaveBeenCalledWith({
      termsOfService: false,
      privacyPolicy: false,
      thirdPartyDisclosure: false,
    })
  })

  it('shows disclosure info text', () => {
    const onChange = vi.fn()
    render(<ConsentForm consents={defaultConsents} onChange={onChange} />)

    expect(screen.getByText(/다른 사용자에게 익명으로 공개됩니다/)).toBeInTheDocument()
  })
})
