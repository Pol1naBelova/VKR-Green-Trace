import {
  YMaps,
  Map,
  Placemark,
  ZoomControl,
  GeolocationControl,
} from "@pbe/react-yandex-maps";

import type { RecyclingPoint } from "../../types";
import styles from "./PointsMap.module.scss";

type PointsMapProps = {
  points: RecyclingPoint[];
  selectedPointId: number | null;
  onSelectPoint: (id: number) => void;
};

const defaultCenter: [number, number] = [55.7558, 37.6176];

export function PointsMap({ points, onSelectPoint }: PointsMapProps) {
  return (
    <div className={styles.mapWrapper}>
      <YMaps
        query={{
          apikey: import.meta.env.VITE_YANDEX_MAPS_API_KEY,
          lang: "ru_RU",
        }}
      >
        <Map
          defaultState={{
            center: defaultCenter,
            zoom: 11,
          }}
          width="100%"
          height="100%"
        >
          <ZoomControl />
          <GeolocationControl />

          {points.map((point) => (
            <Placemark
              key={point.id}
              geometry={[Number(point.latitude), Number(point.longitude)]}
              onClick={() => onSelectPoint(point.id)}
              properties={{
                balloonContentHeader: point.name,
                balloonContentBody: `
                  <div>
                    <p>${point.address}</p>
                    <p>${point.description ?? ""}</p>
                  </div>
                `,
              }}
              modules={["geoObject.addon.balloon"]}
            />
          ))}
        </Map>
      </YMaps>
    </div>
  );
}
