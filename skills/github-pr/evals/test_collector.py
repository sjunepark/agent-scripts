"""Offline coverage of the feedback report and its API calls."""
import unittest
from unittest.mock import Mock

from test_collector_encoding import load_collector


class FeedbackTest(unittest.TestCase):
    def setUp(self):
        self.c = load_collector()

    def test_reactions_skip_only_explicit_zeros(self):
        self.c.gh_json = Mock(return_value=[{"user": {"login": "reviewer"}}])
        comments = [{"id": i, "reactions": {"total_count": 0}} for i in range(1, 51)]
        comments.extend([{"id": 51}, {"id": 52, "reactions": {"total_count": 1}}])
        self.c.collect_comment_reactions("repos/o/r", comments)
        self.assertEqual(self.c.gh_json.call_count, 2)
        self.assertEqual(comments[0]["reaction_details"], [])
        for comment in comments[-2:]:
            self.assertEqual(comment["reaction_details"][0]["user"]["login"], "reviewer")

    def test_head_checks_keep_conclusion_and_reason(self):
        for result, title in [
            ("skipped", "Review skipped: excluded by label configuration"),
            ("neutral", "Review rate limited"),
            ("neutral", "Review failed"),
            ("cancelled", "Review cancelled"),
            ("success", "Finished"),
            (None, "Review in progress"),
        ]:
            with self.subTest(result=result, title=title):
                run = {"app": {"slug": "coderabbitai"}, "output": {"title": title},
                       "status": "completed" if result else "in_progress", "conclusion": result}
                self.c.gh_json = Mock(side_effect=[{"check_runs": [run]}, []])
                checks = self.c.collect_review_checks("repos/o/r", "abc")
                for call in self.c.gh_json.call_args_list:
                    self.assertIn("/commits/abc/", call.args[0][1])
                report = "\n".join(self.c.render_review_checks(checks))
                for expected in ("abc", "coderabbitai", result or "pending", title):
                    self.assertIn(expected, report)

    def test_status_fallback_keeps_latest_matching_reason(self):
        statuses = [{"context": "ci"}, {"context": "CodeRabbit", "state": "success",
                     "description": "Review skipped"}, {"context": "CodeRabbit", "state": "pending"}]
        self.c.gh_json = Mock(side_effect=[self.c.CommandError("checks unavailable"), statuses])
        checks = self.c.collect_review_checks("repos/o/r", "abc")
        report = "\n".join(self.c.render_review_checks(checks))
        self.assertIn("checks unavailable", report)
        self.assertIn("Review skipped", report)
        self.assertNotIn("pending", report)

    def test_empty_commit_message(self):
        self.assertIn("(no message)", self.c.render_commits([{"commit": {"message": ""}}])[2])


if __name__ == "__main__":
    unittest.main()
