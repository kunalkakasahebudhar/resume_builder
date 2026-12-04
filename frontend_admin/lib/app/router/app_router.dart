import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:frontend_admin/features/admin/analytics/presentation/pages/ats_analytics_page.dart';
import 'package:frontend_admin/features/admin/auth/presentation/pages/admin_login_page.dart';
import 'package:frontend_admin/features/admin/auth/presentation/providers/admin_auth_provider.dart';
import 'package:frontend_admin/features/admin/dashboard/presentation/pages/admin_dashboard_page.dart';
import 'package:frontend_admin/features/admin/dashboard/presentation/widgets/admin_layout.dart';
import 'package:frontend_admin/features/admin/profile/presentation/pages/admin_profile_page.dart';
import 'package:frontend_admin/features/admin/resumes/presentation/pages/admin_resumes_page.dart';
import 'package:frontend_admin/features/admin/templates/presentation/pages/template_form_page.dart';
import 'package:frontend_admin/features/admin/templates/presentation/pages/templates_page.dart';
import 'package:frontend_admin/features/admin/users/presentation/pages/user_details_page.dart';
import 'package:frontend_admin/features/admin/users/presentation/pages/users_page.dart';
import 'package:go_router/go_router.dart';

NoTransitionPage<void> _noTransitionPage(GoRouterState state, Widget child) {
  return NoTransitionPage<void>(key: state.pageKey, child: child);
}

String _titleForPath(String path) {
  if (path.startsWith('/admin/users/')) {
    return 'User Profile Details';
  }
  if (path == '/admin/users') {
    return 'Users Management';
  }
  if (path == '/admin/resumes') {
    return 'Resume Documents Management';
  }
  if (path == '/admin/templates/new') {
    return 'Create New Template';
  }
  if (path.startsWith('/admin/templates/')) {
    return 'Edit Template';
  }
  if (path == '/admin/templates') {
    return 'ATS Resume Templates';
  }
  if (path == '/admin/analytics') {
    return 'ATS Analytics & Scoring Engine';
  }
  if (path == '/admin/profile') {
    return 'Admin Profile Settings';
  }
  return 'Dashboard Overview';
}

final appRouterProvider = Provider<GoRouter>((ref) {
  final authNotifier = ref.watch(adminAuthProvider.notifier);
  final refreshListenable = GoRouterRefreshStream(authNotifier.stream);
  ref.onDispose(refreshListenable.dispose);

  return GoRouter(
    initialLocation: '/admin/dashboard',
    refreshListenable: refreshListenable,
    redirect: (BuildContext context, GoRouterState state) {
      final authState = ref.read(adminAuthProvider);
      if (!authState.isInitialized) {
        return null;
      }

      final isAuth = authState.isAuthenticated;
      final isLoggingIn = state.matchedLocation == '/admin/login';
      final isRoot = state.matchedLocation == '/';

      if (!isAuth && !isLoggingIn) {
        return '/admin/login';
      }

      if (isAuth && (isLoggingIn || isRoot)) {
        return '/admin/dashboard';
      }

      return null;
    },
    routes: [
      GoRoute(path: '/', redirect: (context, state) => '/admin/dashboard'),
      GoRoute(
        path: '/admin/login',
        pageBuilder: (context, state) =>
            _noTransitionPage(state, const AdminLoginPage()),
      ),
      ShellRoute(
        pageBuilder: (context, state, child) {
          final currentPath = state.uri.path;
          return NoTransitionPage<void>(
            key: state.pageKey,
            child: AdminLayout(
              title: _titleForPath(currentPath),
              currentPath: currentPath,
              child: child,
            ),
          );
        },
        routes: [
          GoRoute(
            path: '/admin/dashboard',
            pageBuilder: (context, state) =>
                _noTransitionPage(state, const AdminDashboardPage()),
          ),
          GoRoute(
            path: '/admin/users',
            pageBuilder: (context, state) =>
                _noTransitionPage(state, const UsersPage()),
            routes: [
              GoRoute(
                path: ':id',
                pageBuilder: (context, state) {
                  final id = state.pathParameters['id'] ?? '';
                  return _noTransitionPage(state, UserDetailsPage(userId: id));
                },
              ),
            ],
          ),
          GoRoute(
            path: '/admin/resumes',
            pageBuilder: (context, state) =>
                _noTransitionPage(state, const AdminResumesPage()),
          ),
          GoRoute(
            path: '/admin/templates',
            pageBuilder: (context, state) =>
                _noTransitionPage(state, const TemplatesPage()),
            routes: [
              GoRoute(
                path: 'new',
                pageBuilder: (context, state) => _noTransitionPage(
                  state,
                  const TemplateFormPage(templateId: 'new'),
                ),
              ),
              GoRoute(
                path: ':id',
                pageBuilder: (context, state) {
                  final id = state.pathParameters['id'];
                  return _noTransitionPage(
                    state,
                    TemplateFormPage(templateId: id),
                  );
                },
              ),
            ],
          ),
          GoRoute(
            path: '/admin/analytics',
            pageBuilder: (context, state) =>
                _noTransitionPage(state, const AtsAnalyticsPage()),
          ),
          GoRoute(
            path: '/admin/profile',
            pageBuilder: (context, state) =>
                _noTransitionPage(state, const AdminProfilePage()),
          ),
        ],
      ),
    ],
  );
});

class GoRouterRefreshStream extends ChangeNotifier {
  GoRouterRefreshStream(Stream<dynamic> stream) {
    notifyListeners();
    _subscription = stream.asBroadcastStream().listen((_) => notifyListeners());
  }

  late final dynamic _subscription;

  @override
  void dispose() {
    _subscription.cancel();
    super.dispose();
  }
}
