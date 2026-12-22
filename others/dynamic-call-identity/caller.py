from pathlib import Path


class First:
    def perform(self):
        print("first")


class Second:
    def perform(self):
        print("second")


def factory(flag):
    if flag:
        return First()
    return Second()


def side_effect(value):
    print(value)


def audit(flag, dynamic):
    source = Path(__file__)  # call:Path
    side_effect(source)  # call:side_effect
    item = factory(flag)  # call:factory
    item.perform()  # call:perform
    dynamic.perform()  # call:perform
