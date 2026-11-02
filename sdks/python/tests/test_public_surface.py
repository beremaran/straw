import importlib.util
import unittest

import straw


class PublicSurfaceTests(unittest.TestCase):
    def test_rest_only_package_exposes_no_egress_worker(self):
        self.assertNotIn("egress", straw.__all__)
        self.assertIsNone(importlib.util.find_spec("straw.egress"))


if __name__ == "__main__":
    unittest.main()
