import 'package:flutter_test/flutter_test.dart';

import 'package:ai_hot/main.dart';

void main() {
  testWidgets('App renders without crashing', (WidgetTester tester) async {
    await tester.pumpWidget(const MyApp());
    await tester.pumpAndSettle();
    expect(find.text('AI HOT'), findsOneWidget);
  });
}
