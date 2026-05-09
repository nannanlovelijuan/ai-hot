import 'package:flutter_test/flutter_test.dart';
import 'package:provider/provider.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:ai_hot/main.dart';
import 'package:ai_hot/providers/theme_provider.dart';

void main() {
  testWidgets('AiHotApp 启动不崩溃', (WidgetTester tester) async {
    SharedPreferences.setMockInitialValues({});
    final themeProvider = ThemeProvider();

    await tester.pumpWidget(
      MultiProvider(
        providers: [ChangeNotifierProvider.value(value: themeProvider)],
        child: const AiHotApp(),
      ),
    );
    await tester.pumpAndSettle();
    // 路由正常加载，精选页面占位文本可见
    expect(find.text('精选 - 待实现'), findsOneWidget);
  });
}
