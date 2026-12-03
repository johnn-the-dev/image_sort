from PIL import Image
import pathlib
import imagehash
import os
from itertools import combinations
from collections import defaultdict
import shutil

def directory_sort(directory, image_props):
    try:
        p = pathlib.Path(directory)
        files = list(p.glob("*"))

        for file in files:
            try:
                image = Image.open(file)
                pixels = image.height * image.width
                hash = imagehash.phash(image)
                image_props[file] = (pixels, hash)
            
            except Exception as e:
                continue

        return True

    except Exception as e:
        print(f"Error sorting: {e}")
        return False


def grouping(images):
    pairs = []
    connections = defaultdict(set)
    
    for first, second in combinations(images.items(), 2):
        first_path, first_props = first
        second_path, second_props = second

        first_pixels, first_hash = first_props
        second_pixels, second_hash = second_props

        diff = first_hash - second_hash
        if diff <= 10:
            pairs.append((first_path, second_path))

    for pair in pairs:
        pair_1, pair_2 = pair
        connections[pair_1].add(pair_2)
        connections[pair_2].add(pair_1)

    visited = set()
    groups = []

    for image in connections:
        if image in visited:
            continue

        stack = [image]
        group = []

        while stack:
            current = stack.pop()
            if current in visited:
                continue

            visited.add(current)
            group.append(current)
            for neighbor in connections[current]:
                stack.append(neighbor)
        groups.append(group)
        
    return groups


def mover(groups, path, image_props):
    directory = pathlib.Path(path)
    try:
        for i, group in enumerate(groups):
            if len(group) > 1:
                folder = directory / f"group_{i}"
                folder.mkdir(parents=True, exist_ok=True)

                for image in group:
                    shutil.move(image, folder)

            #finish sort in case of ordering per pixels

        return True

    except Exception as e:
        return False


def main():
    user_input = input("Path: ")
    image_props = {}

    result = directory_sort(user_input, image_props)
    if not result:
        print("Sort failed")

    print("Grouping start")
    groups = grouping(image_props)
    if not mover(groups, user_input, image_props):
        print("Error moving images")
        return

    print(f"Succeded with {len(groups)} amount of groups")

if __name__ == "__main__":
    main()