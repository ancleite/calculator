import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import App from './App'

afterEach(() => {
  vi.unstubAllGlobals()
})

type CalculatePayload = { operation: string; a: number; b: number }

type MockedAnswer = Response | Error

// Replaces fetch with a mock of the backend: its n-th answer is answers[n].
// An Error makes the request fail, like a network failure does.
function mockFetch(...answers: MockedAnswer[]) {
  const fetchMock = vi.fn<typeof fetch>()
  for (const answer of answers) {
    if (answer instanceof Error) {
      fetchMock.mockRejectedValueOnce(answer)
    } else {
      fetchMock.mockResolvedValueOnce(answer)
    }
  }
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

function jsonResponse(status: number, body: unknown) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

function resultResponse(result: number) {
  return jsonResponse(200, { result })
}

// The backend reports every error as {"error": "message"}.
function errorResponse(status: number, message: string) {
  return jsonResponse(status, { error: message })
}

function mockCalculateApi(...results: number[]) {
  return mockFetch(...results.map(resultResponse))
}

function expectCalculateRequest(
  fetchMock: ReturnType<typeof mockFetch>,
  callIndex: number,
  expectedPayload: CalculatePayload,
) {
  expect(fetchMock.mock.calls.length).toBeGreaterThan(callIndex)
  const [url, options] = fetchMock.mock.calls[callIndex]

  expect(url).toBe('/api/calculate')
  expect(options?.method).toBe('POST')
  expect(new Headers(options?.headers).get('Content-Type')).toBe('application/json')
  // The operands must be JSON numbers: the backend rejects numeric strings.
  expect(JSON.parse(options?.body as string)).toEqual(expectedPayload)
}

function pressButton(name: string) {
  fireEvent.click(screen.getByRole('button', { name }))
}

function enterNumber(number: string) {
  for (const character of number) {
    pressButton(character === '.' ? 'Decimal point' : character)
  }
}

function readText(element: HTMLElement) {
  return (element.textContent ?? '').replace(/\s+/g, ' ').trim()
}

// Results arrive asynchronously, so both checks retry until they hold.
async function expectDisplay(expected: string) {
  await waitFor(() => expect(readText(screen.getByLabelText('Display'))).toBe(expected))
}

async function expectExpression(expected: string) {
  await waitFor(() => expect(readText(screen.getByLabelText('Expression'))).toBe(expected))
}

const calculations = [
  { buttonName: 'Add', symbol: '+', operation: 'add', first: '10', second: '5', result: 15 },
  { buttonName: 'Subtract', symbol: '−', operation: 'subtract', first: '10', second: '5', result: 5 },
  { buttonName: 'Multiply', symbol: '×', operation: 'multiply', first: '10', second: '5', result: 50 },
  { buttonName: 'Divide', symbol: '÷', operation: 'divide', first: '10', second: '4', result: 2.5 },
]

describe('layout', () => {
  it('renders the application title', () => {
    render(<App />)

    expect(screen.getByRole('heading', { name: 'Calculator' })).toBeInTheDocument()
  })

  it('renders the buttons of a basic calculator', () => {
    render(<App />)

    const expectedButtons = [
      ...'0123456789',
      'Decimal point',
      'Add',
      'Subtract',
      'Multiply',
      'Divide',
      'Equals',
      'Clear',
    ]
    for (const name of expectedButtons) {
      expect(screen.getByRole('button', { name })).toBeInTheDocument()
    }
  })

  it('starts with 0 on the display and an empty expression', async () => {
    render(<App />)

    await expectDisplay('0')
    await expectExpression('')
  })
})

describe('entering numbers', () => {
  it('shows the digits as they are entered', async () => {
    render(<App />)

    enterNumber('123')

    await expectDisplay('123')
    await expectExpression('')
  })

  it('does not show leading zeros', async () => {
    render(<App />)

    enterNumber('007')

    await expectDisplay('7')
  })

  it('enters decimal numbers', async () => {
    render(<App />)

    enterNumber('2.5')

    await expectDisplay('2.5')
  })

  it('shows a leading zero when a number starts with the decimal point', async () => {
    render(<App />)

    enterNumber('.5')

    await expectDisplay('0.5')
  })
})

describe('selecting operators', () => {
  it.each(calculations)(
    'moves the number to the expression when $buttonName is pressed, without calling the backend',
    async ({ buttonName, symbol }) => {
      const fetchMock = mockCalculateApi()
      render(<App />)

      enterNumber('10')
      pressButton(buttonName)

      await expectExpression(`10 ${symbol}`)
      await expectDisplay('10')
      expect(fetchMock).not.toHaveBeenCalled()
    },
  )

  it('starts a new number after an operator, keeping the expression', async () => {
    const fetchMock = mockCalculateApi()
    render(<App />)

    enterNumber('10')
    pressButton('Add')
    enterNumber('5')

    await expectDisplay('5')
    await expectExpression('10 +')
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it('replaces the operator when another one is pressed right after it', async () => {
    const fetchMock = mockCalculateApi()
    render(<App />)

    enterNumber('10')
    pressButton('Add')
    pressButton('Multiply')

    await expectExpression('10 ×')
    expect(fetchMock).not.toHaveBeenCalled()
  })
})

describe('calculating', () => {
  it.each(calculations)(
    'asks the backend to $operation and shows its result',
    async ({ buttonName, symbol, operation, first, second, result }) => {
      const fetchMock = mockCalculateApi(result)
      render(<App />)

      enterNumber(first)
      pressButton(buttonName)
      enterNumber(second)
      expect(fetchMock).not.toHaveBeenCalled()
      pressButton('Equals')

      await expectDisplay(String(result))
      await expectExpression(`${first} ${symbol} ${second} =`)
      expect(fetchMock).toHaveBeenCalledTimes(1)
      expectCalculateRequest(fetchMock, 0, { operation, a: Number(first), b: Number(second) })
    },
  )

  it('sends decimal operands as numbers', async () => {
    const fetchMock = mockCalculateApi(5)
    render(<App />)

    enterNumber('2.5')
    pressButton('Multiply')
    enterNumber('2')
    pressButton('Equals')

    await expectDisplay('5')
    expectCalculateRequest(fetchMock, 0, { operation: 'multiply', a: 2.5, b: 2 })
  })

  it('shows the results returned by the backend instead of calculating locally', async () => {
    // The mocked backend answers with values that are not the real arithmetic
    // results, so this test fails if the frontend does the math itself.
    const fetchMock = mockCalculateApi(42, 100)
    render(<App />)

    enterNumber('1')
    pressButton('Add')
    enterNumber('1')
    pressButton('Multiply')
    await expectDisplay('42')

    enterNumber('2')
    pressButton('Equals')
    await expectDisplay('100')

    expectCalculateRequest(fetchMock, 0, { operation: 'add', a: 1, b: 1 })
    expectCalculateRequest(fetchMock, 1, { operation: 'multiply', a: 42, b: 2 })
  })
})

describe('chaining operations', () => {
  it('calculates each step with the backend as the next operator is pressed', async () => {
    const fetchMock = mockCalculateApi(15, 30)
    render(<App />)

    enterNumber('10')
    pressButton('Add')
    enterNumber('5')
    pressButton('Multiply')

    await expectDisplay('15')
    await expectExpression('10 + 5 ×')
    expect(fetchMock).toHaveBeenCalledTimes(1)
    expectCalculateRequest(fetchMock, 0, { operation: 'add', a: 10, b: 5 })

    enterNumber('2')
    pressButton('Equals')

    await expectDisplay('30')
    await expectExpression('10 + 5 × 2 =')
    expect(fetchMock).toHaveBeenCalledTimes(2)
    expectCalculateRequest(fetchMock, 1, { operation: 'multiply', a: 15, b: 2 })
  })

  it('continues from the result when an operator is pressed after equals', async () => {
    const fetchMock = mockCalculateApi(15, 30)
    render(<App />)

    enterNumber('10')
    pressButton('Add')
    enterNumber('5')
    pressButton('Equals')
    await expectDisplay('15')

    pressButton('Multiply')
    await expectExpression('15 ×')
    enterNumber('2')
    pressButton('Equals')

    await expectDisplay('30')
    expect(fetchMock).toHaveBeenCalledTimes(2)
    expectCalculateRequest(fetchMock, 1, { operation: 'multiply', a: 15, b: 2 })
  })

  it('starts a new calculation when a digit is entered after equals', async () => {
    const fetchMock = mockCalculateApi(15, 14)
    render(<App />)

    enterNumber('10')
    pressButton('Add')
    enterNumber('5')
    pressButton('Equals')
    await expectDisplay('15')

    enterNumber('7')
    await expectDisplay('7')
    await expectExpression('')

    pressButton('Multiply')
    enterNumber('2')
    pressButton('Equals')

    await expectDisplay('14')
    expect(fetchMock).toHaveBeenCalledTimes(2)
    expectCalculateRequest(fetchMock, 1, { operation: 'multiply', a: 7, b: 2 })
  })
})

describe('clearing', () => {
  it('resets the display and the expression', async () => {
    mockCalculateApi()
    render(<App />)

    enterNumber('10')
    pressButton('Add')
    enterNumber('5')
    pressButton('Clear')

    await expectDisplay('0')
    await expectExpression('')
  })

  it('forgets the pending operation, so the next calculation starts from scratch', async () => {
    const fetchMock = mockCalculateApi(5)
    render(<App />)

    enterNumber('10')
    pressButton('Add')
    pressButton('Clear')
    enterNumber('7')
    pressButton('Subtract')
    enterNumber('2')
    pressButton('Equals')

    await expectDisplay('5')
    expect(fetchMock).toHaveBeenCalledTimes(1)
    expectCalculateRequest(fetchMock, 0, { operation: 'subtract', a: 7, b: 2 })
  })
})

describe('backend errors', () => {
  // The mocked backend decides the error, so the operands only matter for the request.
  const backendErrors = [
    { status: 422, message: 'division by zero' },
    { status: 422, message: 'result is out of range' },
    { status: 500, message: 'internal server error' },
  ]

  it.each(backendErrors)(
    'shows the "$message" error returned with status $status',
    async ({ status, message }) => {
      const fetchMock = mockFetch(errorResponse(status, message))
      render(<App />)

      enterNumber('10')
      pressButton('Divide')
      enterNumber('0')
      pressButton('Equals')

      await expectDisplay(message)
      await expectExpression('10 ÷ 0 =')
      expect(fetchMock).toHaveBeenCalledTimes(1)
      expectCalculateRequest(fetchMock, 0, { operation: 'divide', a: 10, b: 0 })
    },
  )

  it('shows the error when a step of a chain fails', async () => {
    const fetchMock = mockFetch(errorResponse(422, 'division by zero'))
    render(<App />)

    enterNumber('10')
    pressButton('Divide')
    enterNumber('0')
    pressButton('Add')

    await expectDisplay('division by zero')
    expect(fetchMock).toHaveBeenCalledTimes(1)
    expectCalculateRequest(fetchMock, 0, { operation: 'divide', a: 10, b: 0 })
  })

  it('tells the user when the backend cannot be reached', async () => {
    mockFetch(new TypeError('Failed to fetch'))
    render(<App />)

    enterNumber('10')
    pressButton('Add')
    enterNumber('5')
    pressButton('Equals')

    await expectDisplay('Could not reach the server')
    await expectExpression('10 + 5 =')
  })

  const unexpectedResponses = [
    {
      description: 'an error page that is not JSON',
      response: () =>
        new Response('<h1>Bad Gateway</h1>', {
          status: 502,
          headers: { 'Content-Type': 'text/html' },
        }),
    },
    {
      description: 'a success response without a result',
      response: () => jsonResponse(200, {}),
    },
  ]

  it.each(unexpectedResponses)(
    'shows a generic message for $description',
    async ({ response }) => {
      mockFetch(response())
      render(<App />)

      enterNumber('10')
      pressButton('Add')
      enterNumber('5')
      pressButton('Equals')

      await expectDisplay('Unexpected response from the server')
    },
  )
})

describe('after an error', () => {
  async function causeDivisionByZeroError() {
    enterNumber('10')
    pressButton('Divide')
    enterNumber('0')
    pressButton('Equals')
    await expectDisplay('division by zero')
  }

  it('starts a new calculation when a digit is entered', async () => {
    const fetchMock = mockFetch(errorResponse(422, 'division by zero'), resultResponse(9))
    render(<App />)
    await causeDivisionByZeroError()

    enterNumber('7')
    await expectDisplay('7')
    await expectExpression('')

    pressButton('Add')
    enterNumber('2')
    pressButton('Equals')

    await expectDisplay('9')
    expect(fetchMock).toHaveBeenCalledTimes(2)
    expectCalculateRequest(fetchMock, 1, { operation: 'add', a: 7, b: 2 })
  })

  it('goes back to 0 when the clear button is pressed', async () => {
    mockFetch(errorResponse(422, 'division by zero'))
    render(<App />)
    await causeDivisionByZeroError()

    pressButton('Clear')

    await expectDisplay('0')
    await expectExpression('')
  })
})
