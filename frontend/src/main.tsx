import { createRoot } from 'react-dom/client';
import App from '@/App.tsx';
// First: it declares the cascade layer order. A layer's place is fixed where it first appears, so importing
// Mantine's layered styles earlier would put Tailwind's preflight ("base") above them and reset their padding/borders.
import '@/app.css';
import '@fontsource-variable/inter';
import '@mantine/core/styles.layer.css';
import '@mantine/notifications/styles.layer.css';
import '@mantine/tiptap/styles.layer.css';

const root = document.getElementById('root');
if (!root) throw new Error('Root element not found');

createRoot(root).render(<App />);
