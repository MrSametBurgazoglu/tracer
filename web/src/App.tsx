import { BrowserRouter, Routes, Route } from "react-router-dom";
import Layout from "./components/Layout";
import { ErrorBoundary } from "./components/ErrorBoundary";
import TraceList from "./pages/TraceList";
import TraceDetail from "./pages/TraceDetail";
import SpanList from "./pages/SpanList";

export default function App() {
  return (
    <BrowserRouter>
      <Layout>
        <ErrorBoundary>
          <Routes>
            <Route path="/" element={<TraceList />} />
            <Route path="/trace/:traceId" element={<TraceDetail />} />
            <Route path="/spans" element={<SpanList />} />
          </Routes>
        </ErrorBoundary>
      </Layout>
    </BrowserRouter>
  );
}
