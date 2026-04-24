import { Component, type ErrorInfo, type ReactNode } from 'react';

interface Props {
  children: ReactNode;
}

interface State {
  error: Error | null;
  httpStatus?: number;
}

export default class ErrorBoundary extends Component<Props, State> {
  state: State = { error: null };

  static getDerivedStateFromError(error: Error): State {
    return { error };
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error('[ErrorBoundary]', error, info);
  }

  render() {
    const { error } = this.state;
    if (!error) return this.props.children;

    const msg = error.message ?? 'Unknown error';
    const status = (error as { httpStatus?: number }).httpStatus;

    let title = 'Something went wrong';
    let detail = msg;
    if (status === 401) { title = '401 — Unauthorized'; detail = 'Please sign in to continue.'; }
    else if (status === 403) { title = '403 — Forbidden'; detail = 'You don\'t have permission to view this page.'; }
    else if (status === 404) { title = '404 — Not Found'; detail = 'The page or resource you\'re looking for doesn\'t exist.'; }
    else if (status === 503) { title = '503 — Service Unavailable'; detail = 'The server is temporarily unavailable. Try again later.'; }

    return (
      <div className="min-h-screen flex items-center justify-center bg-gray-50">
        <div className="text-center p-8">
          <h1 className="text-4xl font-bold text-gray-800 mb-4">{title}</h1>
          <p className="text-gray-600 mb-6">{detail}</p>
          <button
            onClick={() => { this.setState({ error: null }); window.location.href = '/'; }}
            className="px-4 py-2 bg-blue-600 text-white rounded hover:bg-blue-700"
          >
            Go home
          </button>
        </div>
      </div>
    );
  }
}

