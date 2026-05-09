import 'package:flutter/foundation.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:ai_hot/api/items_api.dart';
import 'package:ai_hot/models/item_model.dart';

/// 管理条目列表状态：分页加载、分类筛选、搜索和已读标记。
class ItemsProvider extends ChangeNotifier {
  final ItemsApi _api;

  ItemsProvider(this._api);

  List<ItemModel> _items = [];
  String? _nextCursor;
  bool _isLoading = false;
  String? _error;
  Set<String> _readUrls = {};

  List<ItemModel> get items => _items;
  bool get isLoading => _isLoading;
  String? get error => _error;
  bool get hasMore => _nextCursor != null;
  String? get nextCursor => _nextCursor;

  bool isRead(String url) => _readUrls.contains(url);

  Future<void> init() async {
    final prefs = await SharedPreferences.getInstance();
    _readUrls = Set<String>.from(prefs.getStringList('read_urls') ?? []);
  }

  /// 清空列表并重新加载，用于切换分类、搜索词或翻到指定游标页。
  Future<void> loadFirst({String? category, String? sourceType, String? q, String? mode = 'selected', String? cursor}) async {
    if (_isLoading) return;
    _items = [];
    _nextCursor = null;
    _error = null;
    _isLoading = true;
    notifyListeners();
    try {
      final result = await _api.fetchItems(mode: mode, category: category, sourceType: sourceType, q: q, cursor: cursor);
      _items = result.items;
      _nextCursor = result.nextCursor;
    } catch (e) {
      _error = e.toString();
    } finally {
      _isLoading = false;
      notifyListeners();
    }
  }

  /// 加载下一页，isLoading 时直接跳过防止重复请求。
  Future<void> loadMore({String? category, String? sourceType, String? q, String? mode}) async {
    if (_isLoading || _nextCursor == null) return;
    _isLoading = true;
    notifyListeners();
    try {
      final result = await _api.fetchItems(mode: mode, category: category, sourceType: sourceType, q: q, cursor: _nextCursor);
      _items = [..._items, ...result.items];
      _nextCursor = result.nextCursor;
    } catch (e) {
      _error = e.toString();
    } finally {
      _isLoading = false;
      notifyListeners();
    }
  }

  /// 标记 URL 为已读，持久化到 SharedPreferences。
  Future<void> markRead(String url) async {
    if (_readUrls.contains(url)) return;
    _readUrls.add(url);
    notifyListeners();
    final prefs = await SharedPreferences.getInstance();
    await prefs.setStringList('read_urls', _readUrls.toList());
  }
}
