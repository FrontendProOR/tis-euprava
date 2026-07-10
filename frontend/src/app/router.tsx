import { createBrowserRouter, Navigate } from 'react-router-dom'
import LoginPage from '../auth/pages/LoginPage'
import RegisterPage from '../auth/pages/RegisterPage'
import ProtectedRoute from '../auth/components/ProtectedRoute'
import Layout from '../components/Layout'

import Dashboard from '../pages/Dashboard'
import ProfilePage from '../pages/ProfilePage'
import Citizens from '../pages/Citizens'
import Requests from '../pages/Requests'
import Appointments from '../pages/Appointments'
import Payments from '../pages/Payments'
import Certificates from '../pages/Certificates'
import RequestDetails from '../pages/RequestDetails'
import Offenses from '../pages/Offenses'
import MupReports from '../pages/MupReports'

// ZZS pages
import ZZSHomePage from '../admin/pages/ZZSHomePage'
import AnalyticsPage from '../admin/pages/AnalyticsPage'
import ZZSSurveyRespondPage from '../admin/pages/ZZSSurveyRespondPage'
import ZZSSurveysPage from '../admin/pages/ZZSSurveysPage'
import ZZSImportsPage from '../admin/pages/ZZSImportsPage'
import ZZSReportsPage from '../admin/pages/ZZSReportsPage'

export const router = createBrowserRouter([
  { path: '/login', element: <LoginPage /> },
  { path: '/register', element: <RegisterPage /> },
  {
    path: '/',
    element: <ProtectedRoute />,
    children: [
      { path: '/', element: <Layout />, 
        children: [
          { index: true, element: <Dashboard /> },
          { path: 'profile', element: <ProfilePage /> },
          { path: 'citizens', element: <Citizens /> },
          { path: 'requests', element: <Requests /> },
          { path: 'requests/:id', element: <RequestDetails /> },
          { path: 'appointments', element: <Appointments /> },
          { path: 'offenses', element: <Offenses /> },
          { path: 'mup-reports', element: <MupReports /> },
          { path: 'payments', element: <Payments /> },
          { path: 'certificates', element: <Certificates /> },
          { path: 'zzs', element: <ZZSHomePage /> },
          { path: 'zzs/surveys', element: <ZZSSurveysPage /> },
          { path: 'zzs/imports', element: <ZZSImportsPage /> },
          { path: 'zzs/reports', element: <ZZSReportsPage /> },
          { path: 'zzs/analytics', element: <AnalyticsPage /> },
          { path: 'zzs/survey-respond', element: <ZZSSurveyRespondPage /> },
          { path: '*', element: <Navigate to='/' replace /> },
        ]
      },
    ],
  },
])
