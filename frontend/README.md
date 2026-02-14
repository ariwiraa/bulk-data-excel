# Frontend - Bulk Excel Data Importer

Modern React TypeScript frontend for bulk data import system with real-time progress tracking and beautiful UI.

## 📋 Overview

This frontend provides an intuitive interface for uploading Excel files, monitoring processing progress, and viewing detailed job statistics with a production-grade design system.

## 🛠️ Tech Stack

- **Framework**: React 18
- **Language**: TypeScript
- **Build Tool**: Vite
- **UI Components**: shadcn/ui
- **Styling**: Tailwind CSS
- **State Management**: TanStack Query (React Query)
- **HTTP Client**: Axios
- **Routing**: React Router
- **Form Handling**: React Hook Form
- **Icons**: Lucide React
- **Notifications**: Sonner (toast)

## ✨ Features

### Upload Interface
- Drag-and-drop file upload
- File type validation (.xlsx, .xls, .csv)
- File size validation (max 100MB)
- Instant upload feedback

### Dashboard
- Job listing with status badges
- Real-time progress bars
- Sortable and filterable table
- Responsive grid layout

### Job Detail Page
- Comprehensive statistics cards
- Gradient-accented design
- Color-coded metrics
- Progress tracking
- Error viewing modal
- Download error reports

### UI/UX
- Modern, production-grade design
- Smooth animations and transitions
- Responsive layout (mobile-first)
- Dark mode support (configurable)
- DM Sans typography

## 🚀 Getting Started

### Prerequisites

- Node.js 18+
- npm or yarn

### Setup

#### 1. Install dependencies

```bash
npm install
```

#### 2. Configure environment

```bash
cp .env.example .env
```

Edit `.env`:

```env
VITE_API_BASE_URL=http://localhost:8080
```

#### 3. Start development server

```bash
npm run dev
```

Application runs on `http://localhost:5173`

#### 4. Build for production

```bash
npm run build
```

Built files will be in `dist/` directory.

## 📁 Project Structure

```
src/
├── components/          # Reusable components
│   ├── ui/             # Base UI components (shadcn/ui)
│   │   ├── button.tsx
│   │   ├── card.tsx
│   │   ├── dialog.tsx
│   │   ├── progress.tsx
│   │   └── ...
│   └── features/       # Feature-specific components
│       ├── dashboard/
│       │   ├── JobTable.tsx
│       │   ├── JobDetailCard.tsx
│       │   └── JobErrorModal.tsx
│       └── upload/
│           └── UploadModal.tsx
│
├── pages/              # Page components
│   ├── Dashboard.tsx
│   └── JobDetailPage.tsx
│
├── hooks/              # Custom React hooks
│   └── useJob.ts
│
├── services/           # API client
│   └── api.ts
│
├── types/              # TypeScript types
│   └── job.ts
│
├── utils/              # Utility functions
│   ├── date.ts
│   ├── format.ts
│   └── download.ts
│
├── lib/                # Library configurations
│   └── utils.ts
│
├── main.tsx            # App entry point
└── style.css           # Global styles
```

## 🎨 Design System

### Typography

Using **DM Sans** font family:

```css
font-family: 'DM Sans', system-ui, sans-serif;
```

Font weights:
- Regular: 400
- Medium: 500
- Bold: 700

### Colors

Based on Tailwind CSS with custom theme variables:

```css
/* Primary Colors */
--primary: 222.2 47.4% 11.2%;
--primary-foreground: 210 40% 98%;

/* Success/Error */
--emerald-500: Emerald green for success
--red-500: Red for errors
--blue-500: Blue for info
--purple-500: Purple for processing
```

### Components

All UI components follow shadcn/ui conventions with Tailwind CSS styling:

- **Button**: Various variants (default, outline, ghost)
- **Card**: Container with header and content
- **Progress**: Animated progress bar
- **Dialog**: Modal dialogs
- **Badge**: Status indicators
- **Table**: Data tables with sorting

### Animations

Smooth transitions using Tailwind:

```tsx
// Hover lift effect
className="hover:-translate-y-0.5 transition-all duration-300"

// Fade in background
className="opacity-0 group-hover:opacity-100 transition-opacity"

// Scale on hover
className="hover:scale-[1.02] transition-transform"
```

## 🔌 API Integration

### API Client Setup

```typescript
// src/services/api.ts
import axios from 'axios';

const api = axios.create({
    baseURL: import.meta.env.VITE_API_BASE_URL,
    headers: {
        'Content-Type': 'application/json',
    },
});

export default api;
```

### React Query Hooks

```typescript
// src/hooks/useJob.ts
import { useQuery } from '@tanstack/react-query';
import api from '@/services/api';

export const useJobs = () => {
    return useQuery({
        queryKey: ['jobs'],
        queryFn: async () => {
            const { data } = await api.get('/api/jobs');
            return data;
        },
        refetchInterval: 5000, // Poll every 5 seconds
    });
};

export const useJob = (jobId: string) => {
    return useQuery({
        queryKey: ['job', jobId],
        queryFn: async () => {
            const { data } = await api.get(`/api/jobs/${jobId}`);
            return data;
        },
        refetchInterval: 3000,
    });
};
```

## 🧩 Key Components

### JobTable

Displays list of all jobs with status, progress, and actions.

```tsx
<JobTable
    onViewErrors={(jobId) => setSelectedJobId(jobId)}
    onDownloadReport={(jobId) => handleDownload(jobId)}
/>
```

### JobDetailCard

Shows comprehensive statistics for a single job.

```tsx
<JobDetailCard
    jobId={id}
    onViewErrors={() => setIsErrorModalOpen(true)}
    onDownloadReport={handleDownloadReport}
/>
```

### JobProgressBar

Animated progress bar with percentage.

```tsx
<JobProgressBar
    processedRows={100}
    totalRows={100}
/>
```

### UploadModal

Drag-and-drop file upload interface.

```tsx
<UploadModal
    open={isOpen}
    onOpenChange={setIsOpen}
/>
```

## 🎯 State Management

Using TanStack Query for server state:

```tsx
// Query Client setup
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

const queryClient = new QueryClient({
    defaultOptions: {
        queries: {
            staleTime: 1000 * 60, // 1 minute
            retry: 1,
        },
    },
});

<QueryClientProvider client={queryClient}>
    <App />
</QueryClientProvider>
```

## 🧪 Testing

```bash
# Run tests
npm run test

# Run with coverage
npm run test:coverage

# Run in watch mode
npm run test:watch
```

## 📝 Development

### Adding New Components

1. Create component in appropriate directory:
   - `src/components/ui/` for base UI components
   - `src/components/features/` for feature-specific components

2. Use TypeScript for type safety:

```tsx
interface MyComponentProps {
    title: string;
    onClick: () => void;
}

export const MyComponent: React.FC<MyComponentProps> = ({ title, onClick }) => {
    return (
        <button onClick={onClick}>
            {title}
        </button>
    );
};
```

3. Add to exports if needed

### Adding New Pages

1. Create page in `src/pages/`
2. Add route in `main.tsx`:

```tsx
<Routes>
    <Route path="/" element={<Dashboard />} />
    <Route path="/jobs/:id" element={<JobDetailPage />} />
    <Route path="/new-page" element={<NewPage />} />
</Routes>
```

### Styling Guidelines

Follow these principles:

- Use Tailwind CSS utility classes
- Use `cn()` utility for conditional classes
- Keep components responsive with `sm:`, `md:`, `lg:` prefixes
- Use semantic color tokens (e.g., `text-muted-foreground`)

### Adding shadcn/ui Components

```bash
# Add new component from shadcn/ui
npx shadcn-ui@latest add [component-name]

# Example: Add select component
npx shadcn-ui@latest add select
```

## 🚀 Build & Deployment

### Build

```bash
# Production build
npm run build

# Preview build locally
npm run preview
```

### Environment Variables

Production `.env`:

```env
VITE_API_BASE_URL=https://api.yourdomain.com
```

### Deploy

Built files in `dist/` can be deployed to:

- **Vercel**: `vercel deploy`
- **Netlify**: Drag-drop `dist/` folder
- **AWS S3**: Upload to S3 bucket
- **Nginx**: Serve `dist/` folder

Example Nginx config:

```nginx
server {
    listen 80;
    server_name yourdomain.com;
    root /var/www/dist;
    index index.html;

    location / {
        try_files $uri $uri/ /index.html;
    }
}
```

## 🐛 Troubleshooting

### API connection failed

1. Check `VITE_API_BASE_URL` in `.env`
2. Verify backend server is running
3. Check CORS configuration on backend

### Build errors

1. Clear node_modules: `rm -rf node_modules && npm install`
2. Clear cache: `npm run clean` (if available)
3. Check Node.js version: `node -v` (should be 18+)

### Styling issues

1. Verify Tailwind CSS is properly configured
2. Check `tailwind.config.js` content paths
3. Restart dev server after config changes

## 📦 Key Dependencies

```json
{
  "react": "^18.2.0",
  "react-router-dom": "^6.20.0",
  "@tanstack/react-query": "^5.14.0",
  "axios": "^1.6.2",
  "tailwindcss": "^3.3.0",
  "lucide-react": "^0.294.0",
  "sonner": "^1.2.0"
}
```

## 📄 Scripts

```json
{
  "dev": "vite",                    // Start dev server
  "build": "tsc && vite build",     // Build for production
  "preview": "vite preview",        // Preview production build
  "lint": "eslint . --ext ts,tsx",  // Run ESLint
  "format": "prettier --write ."    // Format code
}
```
