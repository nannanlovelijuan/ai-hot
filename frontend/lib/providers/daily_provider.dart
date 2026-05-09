import 'package:flutter/foundation.dart';
import 'package:ai_hot/api/daily_api.dart';
import 'package:ai_hot/models/daily_model.dart';

/// 管理日报详情和历史列表状态。
class DailyProvider extends ChangeNotifier {
  final DailyApi _api;

  DailyProvider(this._api);

  DailyReport? _current;
  List<DailySummary> _history = [];
  String? _selectedDate;
  bool _isLoading = false;
  String? _error;

  DailyReport? get current => _current;
  List<DailySummary> get history => _history;
  String? get selectedDate => _selectedDate;
  bool get isLoading => _isLoading;
  String? get error => _error;

  /// 按月分组历史列表：key 为 "YYYY年M月"，value 为该月条目列表。
  Map<String, List<DailySummary>> get groupedHistory {
    final result = <String, List<DailySummary>>{};
    for (final s in _history) {
      final parts = s.date.split('-');
      final key = '${parts[0]}年${int.parse(parts[1])}月';
      (result[key] ??= []).add(s);
    }
    return result;
  }

  Future<void> loadCurrent() async {
    _isLoading = true;
    _error = null;
    notifyListeners();
    try {
      _current = await _api.fetchLatest();
      if (_current != null) _selectedDate = _current!.date;
    } catch (e) {
      _error = e.toString();
    } finally {
      _isLoading = false;
      notifyListeners();
    }
  }

  Future<void> loadByDate(String date) async {
    _isLoading = true;
    _error = null;
    notifyListeners();
    try {
      _current = await _api.fetchByDate(date);
      _selectedDate = date;
    } catch (e) {
      _error = e.toString();
    } finally {
      _isLoading = false;
      notifyListeners();
    }
  }

  Future<void> loadHistory() async {
    try {
      _history = await _api.fetchHistory();
      notifyListeners();
    } catch (_) {}
  }

  void selectDate(String date) {
    _selectedDate = date;
    notifyListeners();
    loadByDate(date);
  }
}
