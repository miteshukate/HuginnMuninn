import { useEffect, useState } from 'react';
import { clsx } from 'clsx';

interface ToastMessage {
  id: string;
  type: 'success' | 'error' | 'info';
  message: string;
}

let _listener: ((msg: ToastMessage) => void) | null = null;

export function toast(message: string, type: ToastMessage['type'] = 'info') {
  _listener?.({ id: crypto.randomUUID(), type, message });
}

export function ToastContainer() {
  const [toasts, setToasts] = useState<ToastMessage[]>([]);

  useEffect(() => {
    _listener = (msg) => {
      setToasts(prev => [...prev, msg]);
      setTimeout(() => {
        setToasts(prev => prev.filter(t => t.id !== msg.id));
      }, 4000);
    };
    return () => { _listener = null; };
  }, []);

  return (
    <div className="fixed bottom-4 right-4 space-y-2 z-50">
      {toasts.map(t => (
        <div
          key={t.id}
          className={clsx(
            'px-4 py-3 rounded shadow-lg text-sm font-medium transition-all',
            t.type === 'success' && 'bg-green-600 text-white',
            t.type === 'error' && 'bg-red-600 text-white',
            t.type === 'info' && 'bg-gray-800 text-white',
          )}
        >
          {t.message}
        </div>
      ))}
    </div>
  );
}

