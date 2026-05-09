import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:ai_hot/api/feedback_api.dart';

/// 用户反馈页面。
class FeedbackPage extends StatefulWidget {
  const FeedbackPage({super.key});

  @override
  State<FeedbackPage> createState() => _FeedbackPageState();
}

class _FeedbackPageState extends State<FeedbackPage> {
  final _formKey = GlobalKey<FormState>();
  final _contentCtrl = TextEditingController();
  final _contactCtrl = TextEditingController();
  bool _submitting = false;
  late final FeedbackApi _api;

  @override
  void initState() {
    super.initState();
    _api = RealFeedbackApi(Dio(BaseOptions(baseUrl: const String.fromEnvironment('API_BASE', defaultValue: ''))));
  }

  @override
  void dispose() {
    _contentCtrl.dispose();
    _contactCtrl.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (!_formKey.currentState!.validate()) return;
    setState(() => _submitting = true);
    try {
      await _api.submit(content: _contentCtrl.text, contact: _contactCtrl.text);
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('感谢反馈！')),
      );
      _formKey.currentState!.reset();
      _contentCtrl.clear();
      _contactCtrl.clear();
    } catch (_) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('提交失败，请稍后重试')),
      );
    } finally {
      if (mounted) setState(() => _submitting = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Form(
        key: _formKey,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('意见反馈', style: Theme.of(context).textTheme.headlineSmall),
            const SizedBox(height: 8),
            const Text('欢迎反馈问题、建议或新功能需求。', style: TextStyle(color: Colors.grey)),
            const SizedBox(height: 24),
            TextFormField(
              controller: _contentCtrl,
              maxLines: 6,
              maxLength: 500,
              decoration: const InputDecoration(
                labelText: '反馈内容 *',
                hintText: '请描述你的问题或建议...',
                alignLabelWithHint: true,
                border: OutlineInputBorder(),
              ),
              validator: (v) => (v == null || v.trim().isEmpty) ? '内容不能为空' : null,
            ),
            const SizedBox(height: 16),
            TextFormField(
              controller: _contactCtrl,
              decoration: const InputDecoration(
                labelText: '联系方式（选填）',
                hintText: '邮箱或微信，方便我们回复',
                border: OutlineInputBorder(),
              ),
            ),
            const SizedBox(height: 24),
            SizedBox(
              width: double.infinity,
              child: FilledButton(
                onPressed: _submitting ? null : _submit,
                child: _submitting
                    ? const SizedBox(
                        width: 20,
                        height: 20,
                        child: CircularProgressIndicator(strokeWidth: 2, color: Colors.white),
                      )
                    : const Text('提交反馈'),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
